package model

import (
	"context"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
)

var ChatModel *openai.ChatModel

func init() {
	chatModel, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		BaseURL: "https://openrouter.ai/api/v1", // 模型供应商
		Model:   "google/gemini-3-flash-preview", // 使用的模型版本
		APIKey:  os.Getenv("OPENROUTER_API_KEY"),
	})
	if err != nil {
		panic(err)
	}
	ChatModel = chatModel
}
