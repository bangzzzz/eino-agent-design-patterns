package main

import (
	"context"
	"fmt"
	"log"

	model "github.com/bangzzzz/eino-agent-design-patterns/0_model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	researcher := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一名资深研究分析师。"),
		schema.UserMessage("请研究 2024-2025 年金融领域最值得关注的三个新兴趋势，强调实际应用和潜在影响。输出结构化要点与参考方向。"),
	)

	writer := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一名技术内容写作者。"),
		schema.UserMessage("基于以下研究要点撰写一篇约 500 字的博客，语言清晰易懂，面向普通读者：{research}"),
	)

	editor := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一名资深编辑。"),
		schema.UserMessage("请对以下博客进行润色，使其结构清晰、语气一致、逻辑严谨，并修正语法与用词：{draft}"),
	)

	graph := compose.NewGraph[map[string]any, *schema.Message]()
	_ = graph.AddChatTemplateNode("researcher_tpl", researcher)
	_ = graph.AddChatModelNode("researcher_model", model.ChatModel)
	_ = graph.AddLambdaNode("to_map", compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (map[string]any, error) {
		log.Println("[中间状态] 研究要点:", input.Content)
		return map[string]any{"research": input.Content}, nil
	}))
	_ = graph.AddChatTemplateNode("writer_tpl", writer)
	_ = graph.AddChatModelNode("writer_model", model.ChatModel)
	_ = graph.AddLambdaNode("to_editor_map", compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (map[string]any, error) {
		log.Println("[中间状态] 初稿:", input.Content)
		return map[string]any{"draft": input.Content}, nil
	}))
	_ = graph.AddChatTemplateNode("editor_tpl", editor)
	_ = graph.AddChatModelNode("editor_model", model.ChatModel)

	_ = graph.AddEdge(compose.START, "researcher_tpl")
	_ = graph.AddEdge("researcher_tpl", "researcher_model")
	_ = graph.AddEdge("researcher_model", "to_map")
	_ = graph.AddEdge("to_map", "writer_tpl")
	_ = graph.AddEdge("writer_tpl", "writer_model")
	_ = graph.AddEdge("writer_model", "to_editor_map")
	_ = graph.AddEdge("to_editor_map", "editor_tpl")
	_ = graph.AddEdge("editor_tpl", "editor_model")
	_ = graph.AddEdge("editor_model", compose.END)

	runnable, err := graph.Compile(ctx)
	if err != nil {
		log.Fatalf("compile failed: %v", err)
	}
	result, err := runnable.Invoke(ctx, map[string]any{})
	if err != nil {
		log.Fatalf("invoke failed: %v", err)
	}
	fmt.Println("\n--- 最终结果 (博客) ---")
	fmt.Println(result.Content)
}
