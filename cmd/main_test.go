package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	// "testing"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/responses"
)

func TestGPTApi(t *testing.T) {
	t.Run("PreprocessKnowledge", func(t *testing.T) {
		// Load environment variables from .env file
		err := godotenv.Load()
		if err != nil {
			fmt.Println("Failed to load .env file", "err", err)
		}

		apiKey, ok := os.LookupEnv("OPENAI_API_KEY")
		if !ok {
			fmt.Println("OPENAI_API_KEY not set in environment variables")
			return
		}

		ctx := context.Background()
		client := openai.NewClient(
			option.WithAPIKey(apiKey),
		)
		queriesPath := "attribute/"
		// Get all files in the directory
		files, err := os.ReadDir(queriesPath)
		if err != nil {
			fmt.Println("Error reading directory:", err)
			return
		}
		queries := make([]string, 0)
		for _, file := range files {
			if file.IsDir() {
				continue
			}
			filePath := queriesPath + file.Name()
			fileBytes, err := os.ReadFile(filePath)
			if err != nil {
				fmt.Println("Error reading file:", err)
				continue
			}
			queries = append(queries, string(fileBytes))
		}
		instructionBytes, err := os.ReadFile("cmd/instruction.txt")
		if err != nil {
			fmt.Println("Error reading instruction file:", err)
			return
		}
		instruction := string(instructionBytes)
		id := ""

		for i, question := range queries {
			if i <= 13 {
				continue
			}
			if i >= 52 {
				fmt.Println("Skipping file from", i)
				break
			}
			fmt.Printf("Sleeping for 1 seconds before processing file %d\n", i)
			time.Sleep(18 * time.Second)

			param := responses.ResponseNewParams{
				Input:           responses.ResponseNewParamsInputUnion{OfString: openai.String(question)},
				Instructions:    openai.String(instruction),
				Model:           "gpt-4.1",
				MaxOutputTokens: openai.Int(50000),
				// Reasoning: openai.ReasoningParam{
				// 	Effort: openai.ReasoningEffortMedium,
				// 	// GenerateSummary: openai.ReasoningGenerateSummaryConcise,
				// },
			}

			// if id != "" {
			// 	param.PreviousResponseID = openai.String(id)
			// }

			stream := client.Responses.NewStreaming(ctx, param)
			var completeText string

			for stream.Next() {
				data := stream.Current()
				if data.Response.ID != "" {
					id = data.Response.ID
				}
				print(data.Delta)
				if data.JSON.Text.IsPresent() {
					println()
					println("Finished Content")
					completeText = data.Text
					break
				}
			}

			if stream.Err() != nil {
				panic(stream.Err())
			}

			fmt.Println("Response ID:", id, "Processed:", i+1, "/", len(queries))

			// Save the complete text to a file
			outputFilePath := fmt.Sprintf("attribute/%s", files[i].Name())
			err = os.WriteFile(outputFilePath, []byte(completeText), 0644)
			if err != nil {
				fmt.Println("Error writing to file:", err)
				continue
			}
			fmt.Printf("Saved output to %s\n", outputFilePath)

		}
	})

	t.Run("VectorStore", func(t *testing.T) {
		// Load environment variables from .env file
		err := godotenv.Load()
		if err != nil {
			fmt.Println("Failed to load .env file", "err", err)
		}

		apiKey, ok := os.LookupEnv("OPENAI_API_KEY")
		if !ok {
			fmt.Println("OPENAI_API_KEY not set in environment variables")
			return
		}

		fmt.Print("OPENAI_API_KEY: ", apiKey, "\n")
	})
}
