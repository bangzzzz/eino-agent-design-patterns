package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	mdl "github.com/bangzzzz/eino-agent-design-patterns/0_model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	type Ctx struct {
		Task     string
		Code     string
		Critique string
		Iter     int
	}

	buildGen := compose.InvokableLambda(func(ctx context.Context, in Ctx) ([]*schema.Message, error) {
		if in.Iter == 0 {
			return []*schema.Message{schema.UserMessage(in.Task)}, nil
		}
		return []*schema.Message{
			schema.UserMessage(in.Task),
			schema.UserMessage("Please refine the code using the critiques provided."),
			schema.UserMessage("Previous code:\n" + in.Code),
			schema.UserMessage("Critique:\n" + in.Critique),
		}, nil
	})

	takeCode := compose.InvokableLambda(func(ctx context.Context, m *schema.Message) (string, error) {
		return m.Content, nil
	})

	buildReflect := compose.InvokableLambda(func(ctx context.Context, in Ctx) ([]*schema.Message, error) {
		sys := "You are a senior software engineer and an expert in Python.\nYour role is to perform a meticulous code review.\nCritically evaluate the provided Python code based on the original task requirements.\nLook for bugs, style issues, missing edge cases, and areas for improvement.\nIf the code is perfect and meets all requirements, respond with the single phrase 'CODE_IS_PERFECT'.\nOtherwise, provide a bulleted list of your critiques."
		return []*schema.Message{
			schema.SystemMessage(sys),
			schema.UserMessage("Original Task:\n" + in.Task + "\n\nCode to Review:\n" + in.Code),
		}, nil
	})

	takeCritique := compose.InvokableLambda(func(ctx context.Context, m *schema.Message) (string, error) {
		return m.Content, nil
	})

	combine := compose.InvokableLambda(func(ctx context.Context, in struct {
		C    Ctx
		Crit string
	}) (Ctx, error) {
		return Ctx{Task: in.C.Task, Code: in.C.Code, Critique: in.Crit, Iter: in.C.Iter}, nil
	})

	wf := compose.NewWorkflow[Ctx, Ctx]()
	wf.AddLambdaNode("gen_msgs", buildGen).AddInput(compose.START)
	wf.AddChatModelNode("gen_model", mdl.ChatModel).AddInput("gen_msgs")
	wf.AddLambdaNode("code_str", takeCode).AddInput("gen_model")
	wf.AddLambdaNode("ctx_with_code", compose.InvokableLambda(func(ctx context.Context, in struct {
		Code string
		C    Ctx
	}) (Ctx, error) {
		return Ctx{Task: in.C.Task, Code: in.Code, Critique: in.C.Critique, Iter: in.C.Iter}, nil
	})).
		AddInput("code_str", compose.MapFields("", "Code")).
		AddInput(compose.START, compose.MapFields("", "C"))

	wf.AddLambdaNode("reflect_msgs", buildReflect).AddInput("ctx_with_code")
	wf.AddChatModelNode("reflect_model", mdl.ChatModel).AddInput("reflect_msgs")
	wf.AddLambdaNode("crit_str", takeCritique).AddInput("reflect_model")
	wf.AddLambdaNode("ctx_out", combine).
		AddInput("ctx_with_code", compose.MapFields("", "C")).
		AddInput("crit_str", compose.MapFields("", "Crit"))
	wf.End().AddInput("ctx_out")

	runnable, err := wf.Compile(ctx)
	if err != nil {
		log.Fatal(err)
	}

	task := "Your task is to create a Python function named `calculate_factorial`.\nThis function should do the following:\n1.  Accept a single integer `n` as input.\n2.  Calculate its factorial (n!).\n3.  Include a clear docstring explaining what the function does.\n4.  Handle edge cases: The factorial of 0 is 1.\n5.  Handle invalid input: Raise a ValueError if the input is a negative number."
	state := Ctx{Task: task, Iter: 0}
	maxIter := 3
	for i := 0; i < maxIter; i++ {
		fmt.Println("\n========================= REFLECTION LOOP: ITERATION", i+1, "=========================")
		out, err := runnable.Invoke(ctx, state)
		if err != nil {
			log.Fatal(err)
		}
		state = out
		fmt.Println("\n--- Generated/Refined Code ---\n" + state.Code)
		fmt.Println("\n--- Critique ---\n" + state.Critique)
		if strings.Contains(state.Critique, "CODE_IS_PERFECT") {
			break
		}
		state.Iter++
		time.Sleep(300 * time.Millisecond)
	}

	fmt.Println("\n============================== FINAL RESULT ==============================")
	fmt.Println("\nFinal refined code after the reflection process:\n")
	fmt.Println(state.Code)
}
