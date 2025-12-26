package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	model "github.com/bangzzzz/eino-agent-design-patterns/0_model"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
)

func bookingHandler(request string) string {
	return "Booking Handler processed request: '" + request + "'. Result: Simulated booking action."
}

func infoHandler(request string) string {
	return "Info Handler processed request: '" + request + "'. Result: Simulated information retrieval."
}

func unclearHandler(request string) string {
	return "Coordinator could not delegate request: '" + request + "'. Please clarify."
}

func routeDecision(ctx context.Context, cm *openai.ChatModel, request string) (string, error) {
	msgs := []*schema.Message{
		schema.SystemMessage("Analyze the user's request and determine which specialist handler should process it. - If the request is related to booking flights or hotels, output 'booker'. - For all other general information questions, output 'info'. - If the request is unclear or doesn't fit either category, output 'unclear'. ONLY output one word: 'booker', 'info', or 'unclear'."),
		schema.UserMessage(request),
	}
	msg, err := cm.Generate(ctx, msgs)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(strings.ToLower(msg.Content)), nil
}

func delegate(ctx context.Context, cm *openai.ChatModel, request string) (string, error) {
	d, err := routeDecision(ctx, cm, request)
	if err != nil {
		return "", err
	}
	switch d {
	case "booker":
		return bookingHandler(request), nil
	case "info":
		return infoHandler(request), nil
	default:
		return unclearHandler(request), nil
	}
}

func main() {
	ctx := context.Background()

	fmt.Println("--- Running with a booking request ---")
	requestA := "Book me a flight to London."
	resultA, err := delegate(ctx, model.ChatModel, requestA)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Final Result A: " + resultA)

	fmt.Println("\n--- Running with an info request ---")
	requestB := "What is the capital of Italy?"
	resultB, err := delegate(ctx, model.ChatModel, requestB)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Final Result B: " + resultB)

	fmt.Println("\n--- Running with an unclear request ---")
	requestC := "Tell me about quantum physics."
	resultC, err := delegate(ctx, model.ChatModel, requestC)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Final Result C: " + resultC)
}
