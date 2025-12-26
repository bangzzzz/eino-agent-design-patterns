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

	topic := "The importance of Reinforcement Learning in AI"

	planPrompt := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("You are an expert technical writer and content strategist. Create a clear, actionable plan before writing."),
		schema.UserMessage("Create a bullet-point plan for a summary on the topic: '{topic}'. Keep it focused and actionable."),
	)

	summaryPrompt := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("Write a concise (~200 words), engaging summary based on the given plan. Output with two sections: \n### Plan\n- bullets\n\n### Summary\n- concise text."),
		schema.UserMessage("Topic: {topic}\n\nPlan:\n{plan}"),
	)

	wf := compose.NewWorkflow[map[string]any, *schema.Message]()

	wf.AddChatTemplateNode("plan_tpl", planPrompt).AddInput(compose.START)
	wf.AddChatModelNode("plan_model", mdl.ChatModel).AddInput("plan_tpl")
	wf.AddLambdaNode("to_plan_map", compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (map[string]any, error) {
		log.Println("plan model output:", input.Content)
		return map[string]any{"plan": input.Content}, nil
	})).AddInput("plan_model")

	wf.AddChatTemplateNode("summary_tpl", summaryPrompt).
		AddInput("to_plan_map", compose.MapFields("plan", "plan")).
		AddInput(compose.START, compose.MapFields("topic", "topic"))
	wf.AddChatModelNode("summary_model", mdl.ChatModel).AddInput("summary_tpl")
	wf.End().AddInput("summary_model")

	runnable, err := wf.Compile(ctx)
	if err != nil {
		log.Fatalf("compile failed: %v", err)
	}

	fmt.Println("## Running the planning and writing task ##")
	result, err := runnable.Invoke(ctx, map[string]any{"topic": topic})
	if err != nil {
		log.Fatalf("invoke failed: %v", err)
	}

	fmt.Println("\n---\n## Task Result ##\n---")
	fmt.Println(result.Content)
}
