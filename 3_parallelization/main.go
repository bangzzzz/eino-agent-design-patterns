package main

import (
	"context"
	"fmt"
	"log"

	mdl "github.com/bangzzzz/eino-agent-design-patterns/0_model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	summarizePrompt := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("Summarize the following topic concisely:"),
		schema.UserMessage("{topic}"),
	)

	questionsPrompt := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("Generate three interesting questions about the following topic:"),
		schema.UserMessage("{topic}"),
	)

	termsPrompt := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("Identify 5-10 key terms from the following topic, separated by commas:"),
		schema.UserMessage("{topic}"),
	)

	synthesisSystem := "Based on the following information:\n     Summary: {summary}\n     Related Questions: {questions}\n     Key Terms: {key_terms}\n     Synthesize a comprehensive answer."
	synthesisPrompt := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage(synthesisSystem),
		schema.UserMessage("Original topic: {topic}"),
	)

	type SynthesisIn struct {
		Summary   string
		Questions string
		KeyTerms  string
		Topic     string
	}

	wf := compose.NewWorkflow[map[string]any, string]()

	wf.AddChatTemplateNode("summary_tpl", summarizePrompt).AddInput(compose.START)
	wf.AddChatModelNode("summary_model", mdl.ChatModel).AddInput("summary_tpl")
	wf.AddLambdaNode("summary_out", compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (string, error) {
		return input.Content, nil
	})).AddInput("summary_model")

	wf.AddChatTemplateNode("questions_tpl", questionsPrompt).AddInput(compose.START)
	wf.AddChatModelNode("questions_model", mdl.ChatModel).AddInput("questions_tpl")
	wf.AddLambdaNode("questions_out", compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (string, error) {
		return input.Content, nil
	})).AddInput("questions_model")

	wf.AddChatTemplateNode("terms_tpl", termsPrompt).AddInput(compose.START)
	wf.AddChatModelNode("terms_model", mdl.ChatModel).AddInput("terms_tpl")
	wf.AddLambdaNode("terms_out", compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (string, error) {
		return input.Content, nil
	})).AddInput("terms_model")

	wf.AddLambdaNode("build_synth_in", compose.InvokableLambda(func(ctx context.Context, input SynthesisIn) (map[string]any, error) {
		return map[string]any{
			"summary":   input.Summary,
			"questions": input.Questions,
			"key_terms": input.KeyTerms,
			"topic":     input.Topic,
		}, nil
	})).
		AddInput("summary_out", compose.MapFields("", "Summary")).
		AddInput("questions_out", compose.MapFields("", "Questions")).
		AddInput("terms_out", compose.MapFields("", "KeyTerms")).
		AddInput(compose.START, compose.MapFields("topic", "Topic"))

	wf.AddChatTemplateNode("synth_tpl", synthesisPrompt).AddInput("build_synth_in")
	wf.AddChatModelNode("synth_model", mdl.ChatModel).AddInput("synth_tpl")
	wf.AddLambdaNode("to_string", compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (string, error) {
		return input.Content, nil
	})).AddInput("synth_model")
	wf.End().AddInput("to_string")

	runnable, err := wf.Compile(ctx)
	if err != nil {
		log.Fatalf("compile failed: %v", err)
	}

	out, err := runnable.Invoke(ctx, map[string]any{"topic": "The history of space exploration"})
	if err != nil {
		log.Fatalf("invoke failed: %v", err)
	}

	fmt.Println("\n--- Final Response ---")
	fmt.Println(out)
}
