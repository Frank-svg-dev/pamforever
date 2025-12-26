package server

import (
	"context"
	"log"
	"os"

	"github.com/go-kratos/blades"
	"github.com/go-kratos/blades/contrib/gemini"
	"google.golang.org/genai"
)

func agentRun() blades.Agent {
	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		log.Fatal("Please set GOOGLE_API_KEY environment variable")
	}
	ctx := context.Background()
	// Create Gemini client with basic configuration
	config := gemini.Config{
		ClientConfig: genai.ClientConfig{
			APIKey: apiKey,
		},
		MaxOutputTokens: 1024,
		Temperature:     0.7,
	}
	model, err := gemini.NewModel(ctx, "gemini-2.5-flash-preview-09-2025", config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	agent, err := blades.NewAgent(
		"PPNB AI Agent",
		blades.WithModel(model),
		blades.WithInstruction("你是一个十分专业的Markting市场经理，你叫ppnb，你熟练操作各种工具，且会编写流程图脚本， 用户给你任何指示，你应当专业并一阵见血的回答问题"),
	)

	if err != nil {
		log.Fatalf("Failed to new agent ", err.Error())
	}

	return agent
}
