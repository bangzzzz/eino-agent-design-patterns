package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	mdl "github.com/bangzzzz/eino-agent-design-patterns/0_model"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type searchArgs struct {
	Query string `json:"query"`
}

type searchTool struct{}

func (searchTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "search_information",
		Desc: "Provides factual information on a given topic. Use this for queries like 'capital of France' or 'weather in London?'.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"query": {
				Type:     schema.String,
				Required: true,
				Desc:     "Search query, e.g. 'capital of France'",
			},
		}),
	}, nil
}

func (searchTool) InvokableRun(_ context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	var args searchArgs
	if err := json.Unmarshal([]byte(argumentsInJSON), &args); err != nil {
		return "", err
	}
	q := args.Query
	results := map[string]string{
		"weather in london":   "The weather in London is currently cloudy with a temperature of 15°C.",
		"capital of france":   "The capital of France is Paris.",
		"population of earth": "The estimated population of Earth is around 8 billion people.",
		"tallest mountain":    "Mount Everest is the tallest mountain above sea level.",
	}
	if out, ok := results[strings.ToLower(q)]; ok {
		return out, nil
	}
	return fmt.Sprintf("Simulated search result for '%s': No specific information found, but the topic seems interesting.", q), nil
}

func runQuery(ctx context.Context, query string) error {
	msgs := []*schema.Message{
		schema.SystemMessage("You are a helpful assistant."),
		schema.UserMessage(query),
	}
	tm, err := mdl.ChatModel.WithTools([]*schema.ToolInfo{mustToolInfo(ctx, searchTool{})})
	if err != nil {
		return err
	}
	var tcm model.ToolCallingChatModel = tm
	history := msgs
	for i := 0; i < 8; i++ {
		out, err := tcm.Generate(ctx, history)
		if err != nil {
			return err
		}
		if len(out.ToolCalls) == 0 {
			fmt.Println("\n--- Final Agent Response ---")
			fmt.Println(out.Content)
			break
		}
		history = append(history, out)
		for _, tc := range out.ToolCalls {
			var res string
			if tc.Function.Name == "search_information" {
				r, err := (searchTool{}).InvokableRun(ctx, tc.Function.Arguments)
				if err != nil {
					return err
				}
				res = r
			} else {
				res = fmt.Sprintf("Unknown tool '%s'", tc.Function.Name)
			}
			history = append(history, schema.ToolMessage(res, tc.ID, schema.WithToolName(tc.Function.Name)))
		}
	}
	return nil
}

func mustToolInfo(ctx context.Context, t searchTool) *schema.ToolInfo {
	info, err := t.Info(ctx)
	if err != nil {
		panic(err)
	}
	return info
}

func main() {
	ctx := context.Background()

	queries := []string{
		"What is the capital of France?",
		"What's the weather like in London?",
		"Tell me something about dogs.",
	}
	for _, q := range queries {
		fmt.Println("\n--- Running Agent with Query:", q, "---")
		if err := runQuery(ctx, q); err != nil {
			log.Fatal(err)
		}
	}
}
