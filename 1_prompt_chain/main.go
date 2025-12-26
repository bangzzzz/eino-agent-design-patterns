package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	model "github.com/bangzzzz/eino-agent-design-patterns/0_model"
)

func main() {
	ctx := context.Background()
    // --- 1. 定义 Step 1: 生成标题 ---
    // Input: map[string]any{"topic": "..."} -> Output: []*schema.Message
    titlePrompt := prompt.FromMessages(
        schema.FString,
        schema.SystemMessage("你是一个技术博客专家。"),
        schema.UserMessage("请为主题为 {topic} 的文章想一个吸引人的标题，只返回标题本身，不要其他废话。"),
    )

    // --- 2. 定义 Step 2: 生成大纲 ---
    // Input: map[string]any{"title": "..."} -> Output: []*schema.Message
    outlinePrompt := prompt.FromMessages(
        schema.FString,
        schema.SystemMessage("你是一个资深架构师。"),
        schema.UserMessage("请为标题为 '{title}' 的文章写一个简短的大纲。"),
    )

	// --- 3. 构建 Chain (编排) ---
	// 泛型定义: [整个链的输入类型, 整个链的输出类型]
	// 这里我们输入是 topic (string), 输出是最终的大纲 (Message)
	chain := compose.NewChain[map[string]any, *schema.Message]()

	// 节点 A: 渲染标题 Prompt
	chain.AppendChatTemplate(titlePrompt)

	// 节点 B: 调用模型生成标题
	chain.AppendChatModel(model.ChatModel)

	// 节点 C (关键): 类型转换 (Message -> Map)
	// 上一步模型的输出是 *schema.Message，我们需要把它变成下一步 Prompt 需要的 map
	chain.AppendLambda(compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (map[string]any, error) {
		generatedTitle := input.Content
		fmt.Printf("[中间状态] 生成的标题: %s\n", generatedTitle)
		
		// 构造下一步的输入参数
		return map[string]any{"title": generatedTitle}, nil
	}))

	// 节点 D: 渲染大纲 Prompt
	chain.AppendChatTemplate(outlinePrompt)

	// 节点 E: 调用模型生成大纲
	chain.AppendChatModel(model.ChatModel)

	// --- 4. 编译并运行 ---
	runnable, err := chain.Compile(ctx)
	if err != nil {
		log.Fatalf("compile failed: %v", err)
	}

	// 执行链
	input := map[string]any{"topic": "Eino Framework for Golang Developers"}
	result, err := runnable.Invoke(ctx, input)
	if err != nil {
		log.Fatalf("invoke failed: %v", err)
	}

	fmt.Println("\n--- 最终结果 (大纲) ---")
	fmt.Println(result.Content)
}
