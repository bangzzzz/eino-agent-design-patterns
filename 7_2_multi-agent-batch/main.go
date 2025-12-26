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

	// Agent A: 研究员 A
	researcherA := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一名资深研究分析师。"),
		schema.UserMessage("请研究 2024-2025 年金融领域最值得关注的三个新兴趋势，强调实际应用和潜在影响。输出结构化要点与参考方向。"),
	)

	// Agent B: 研究员 B（技术与监管视角）
	researcherB := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一名资深研究分析师（技术与监管视角）。"),
		schema.UserMessage("请从技术演进与监管政策角度，研究 2024-2025 年人工智能在金融领域的关键趋势与风险缓释措施，输出结构化要点。"),
	)

	// Agent C: 汇总与整合
	summarizer := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一名资深策略分析师，负责对多来源研究进行去重、整合与总结。"),
		schema.UserMessage("请综合以下两位研究员的要点，进行去重与结构化整合，输出清晰的结论与建议。\n\n[研究员A]\n{a}\n\n[研究员B]\n{b}"),
	)

	graph := compose.NewGraph[map[string]any, *schema.Message]()
	_ = graph.AddChatTemplateNode("researcherA_tpl", researcherA)
	_ = graph.AddChatModelNode("researcherA_model", model.ChatModel, compose.WithOutputKey("a"))

	_ = graph.AddChatTemplateNode("researcherB_tpl", researcherB)
	_ = graph.AddChatModelNode("researcherB_model", model.ChatModel, compose.WithOutputKey("b"))

	_ = graph.AddChatTemplateNode("summarizer_tpl", summarizer)
	_ = graph.AddChatModelNode("summarizer_model", model.ChatModel)

	_ = graph.AddEdge(compose.START, "researcherA_tpl")
	_ = graph.AddEdge(compose.START, "researcherB_tpl")
	_ = graph.AddEdge("researcherA_tpl", "researcherA_model")
	_ = graph.AddEdge("researcherB_tpl", "researcherB_model")

	_ = graph.AddEdge("researcherA_model", "summarizer_tpl")
	_ = graph.AddEdge("researcherB_model", "summarizer_tpl")
	_ = graph.AddEdge("summarizer_tpl", "summarizer_model")
	_ = graph.AddEdge("summarizer_model", compose.END)

	runnable, err := graph.Compile(ctx)
	if err != nil {
		log.Fatalf("compile failed: %v", err)
	}
	result, err := runnable.Invoke(ctx, map[string]any{})
	if err != nil {
		log.Fatalf("invoke failed: %v", err)
	}
	fmt.Println("\n--- 最终结果 (汇总) ---")
	fmt.Println(result.Content)
}
