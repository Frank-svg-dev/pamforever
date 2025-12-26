package main

import (
	"context"
	"log"
	"os"

	"github.com/go-kratos/blades"
	"github.com/go-kratos/blades/contrib/gemini"
	"google.golang.org/genai"
)

func main() {
	// Get API key from environment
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
		blades.WithInstruction("你是一个十分专业的k8s专家"),
	)

	if err != nil {
		log.Fatalf("Failed to new agent ", err.Error())
	}

	input := blades.UserMessage("你是谁?")
	runner := blades.NewRunner(agent)
	output, err := runner.Run(context.Background(), input)
	if err != nil {
		log.Fatal(err)
	}
	log.Println(output.Text())
}
