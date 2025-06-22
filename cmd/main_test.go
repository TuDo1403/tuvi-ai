package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
	"tuvi/internal/agent"
	"tuvi/internal/tool"
	"tuvi/internal/util"

	"github.com/ethereum/go-ethereum/log"
	"github.com/joho/godotenv"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/responses"
)

func TestGPTApi(t *testing.T) {
	cwd, _ := os.Getwd()
	fmt.Println("Current working directory:", cwd)

	// Load environment variables from .env file
	err := godotenv.Load("../.env")
	if err != nil {
		fmt.Println("Failed to load .env file", "err", err)
	}

	apiKey, ok := os.LookupEnv("OPENAI_API_KEY")
	if !ok {
		fmt.Println("OPENAI_API_KEY not set in environment variables")
		return
	}

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)
	ctx := context.Background()
	interval := 15 * time.Second

	t.Run("PreprocessKnowledge", func(t *testing.T) {
		queriesPath := "../data/tag/0/"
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
		instructionBytes, err := os.ReadFile("./instruction.txt")
		if err != nil {
			fmt.Println("Error reading instruction file:", err)
			return
		}
		instruction := string(instructionBytes)
		id := ""

		for i, question := range queries {
			if i <= 23 {
				continue
			}
			// if i >= 52 {
			// 	fmt.Println("Skipping file from", i)
			// 	break
			// }
			fmt.Printf("Sleeping for %v seconds before processing file %d\n", interval.String(), i)
			time.Sleep(interval)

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
			outputFilePath := fmt.Sprintf("../data/tag/latest/%s", files[i].Name())
			err = os.WriteFile(outputFilePath, []byte(completeText), 0644)
			if err != nil {
				fmt.Println("Error writing to file:", err)
				continue
			}
			fmt.Printf("Saved output to %s\n", outputFilePath)

		}
	})

	t.Run("VectorStore", func(t *testing.T) {
		attrPath := "../data/tag/latest/"
		dtPath := "../data/preprocessed/0/"

		// Get all files in the directory
		attrs, err := os.ReadDir(attrPath)
		if err != nil {
			fmt.Println("Error reading directory:", err)
			return
		}
		files, err := os.ReadDir(dtPath)
		if err != nil {
			fmt.Println("Error reading directory:", err)
			return
		}

		// vs, err := client.VectorStores.New(ctx, openai.VectorStoreNewParams{
		// 	ChunkingStrategy: openai.FileChunkingStrategyParamUnion{
		// 		OfAuto: &openai.AutoFileChunkingStrategyParam{},
		// 	},
		// 	Name: openai.String("tu vi knowledge"),
		// })
		// if err != nil {
		// 	var apierr *openai.Error
		// 	if errors.As(err, &apierr) {
		// 		t.Log(string(apierr.DumpRequest(true)))
		// 	}
		// 	t.Fatalf("err should be nil: %s", err.Error())
		// }

		// vsId := vs.ID
		vsId := "vs_6803b810c2ec8191a0f2ae8d5477657f"
		fmt.Println("VectorStore ID:", vsId)

		for i, file := range files {
			if i <= 38 {
				continue
			}

			if file.IsDir() {
				continue
			}

			fmt.Println("Processing file:", file.Name(), "with index", i)

			rdr, err := os.Open(dtPath + file.Name())
			if err != nil {
				t.Fatalf("err should be nil: %s", err.Error())
			}
			fileParam := openai.FileNewParams{
				File:    rdr,
				Purpose: openai.FilePurposeAssistants,
			}

			file, err := client.VectorStores.Files.UploadAndPoll(ctx, vsId, fileParam, 100)

			if err != nil {
				var apierr *openai.Error
				if errors.As(err, &apierr) {
					t.Log(string(apierr.DumpRequest(true)))
				}
				t.Fatalf("err should be nil: %s", err.Error())
			}
			if file == nil {
				t.Fatalf("file should not be nil")
			}
			if file.ID == "" {
				t.Fatalf("file.ID should not be empty")
			}
			if file.VectorStoreID != vsId {
				t.Fatalf("file.VectorStoreID should be %s, but got %s", vsId, file.VectorStoreID)
			}
			fmt.Println("File ID:", file.ID)

			rawAttr, err := os.ReadFile(attrPath + attrs[i].Name())
			if err != nil {
				t.Fatalf("Failed to read file: %v", err)
			}
			var attr map[string]openai.VectorStoreFileUpdateParamsAttributeUnion
			err = util.JsonObj2KeyValueMap(rawAttr, &attr)
			if err != nil {
				t.Fatalf("Failed to unmarshal JSON: %v", err)
			}

			res, err := client.VectorStores.Files.Update(ctx, vsId, file.ID, openai.VectorStoreFileUpdateParams{Attributes: attr})
			if err != nil {
				var apierr *openai.Error
				if errors.As(err, &apierr) {
					t.Log(string(apierr.DumpRequest(true)))
				}
				t.Fatalf("err should be nil: %s", err.Error())
			}
			if res == nil {
				t.Fatalf("res should not be nil")
			}
			if res.ID != file.ID {
				t.Fatalf("res.ID should be %s, but got %s", file.ID, res.ID)
			}
			if res.VectorStoreID != vsId {
				t.Fatalf("res.VectorStoreID should be %s, but got %s", vsId, res.VectorStoreID)
			}
		}
	})

	t.Run("SemanticSearch", func(t *testing.T) {
		userQuery := "Vô chính diệu sát tinh độc thủ hợp hành với mệnh thì sao?"
		vsId := "vs_6803b810c2ec8191a0f2ae8d5477657f"

		res, err := client.VectorStores.Search(ctx, vsId, openai.VectorStoreSearchParams{
			Query: openai.VectorStoreSearchParamsQueryUnion{
				OfString: openai.String(userQuery),
			}})

		if err != nil {
			var apierr *openai.Error
			if errors.As(err, &apierr) {
				t.Log(string(apierr.DumpRequest(true)))
			}
			t.Fatalf("err should be nil: %s", err.Error())
		}
		if res == nil {
			t.Fatalf("res should not be nil")
		}

		content, err := util.FormatVectorSearchResponse(res)
		if err != nil {
			t.Fatalf("err should be nil: %s", err.Error())
		}

		// fmt.Println("Search results:", content)
		instruction := fmt.Sprintf("User query: %s\n Produce a concise answer to the query based on the provided sources. Don't ever guess. Use the provided knowledge.", userQuery)

		response, _, err := util.GenerateResponse(ctx, &client, instruction, content, "gpt-4.1", "")
		if err != nil {
			t.Fatalf("err should be nil: %s", err.Error())
		}
		print(response)
	})
}

func TestAgent(t *testing.T) {
	// Logging setup
	logger := log.NewLogger(log.NewTerminalHandlerWithLevel(os.Stdout, log.LevelTrace, true))
	log.SetDefault(logger)

	cwd, _ := os.Getwd()
	fmt.Println("Current working directory:", cwd)

	// Load environment variables from .env file
	err := godotenv.Load("../.env")
	if err != nil {
		fmt.Println("Failed to load .env file", "err", err)
	}

	apiKey, ok := os.LookupEnv("OPENAI_API_KEY")
	if !ok {
		fmt.Println("OPENAI_API_KEY not set in environment variables")
		return
	}
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)
	ctx := context.Background()
	tool := tool.NewTool()
	t.Run("FunctionCalling", func(t *testing.T) {
		knlAgent := agent.NewTuviKnowledgeAgent(&client, ctx, tool, "vs_6803b810c2ec8191a0f2ae8d5477657f", "gpt-4.1-mini", 50000, 50000, false)
		mstAgent := agent.NewTuviMasterAgent(&client, ctx, tool, "o4-mini", 50000)

		tool.RegisterAgent("tuvi_knowledge_agent", knlAgent)
		tool.RegisterAgent("tuvi_master_agent", mstAgent)

		query, err := os.ReadFile("./input.txt")
		if err != nil {
			t.Fatal("Failed to read input file", "err", err)
		}

		answer, err := mstAgent.ProcessUserQuery(string(query))
		if err != nil {
			t.Fatal("Failed to process user query", "err", err)
		}

		fmt.Println("Answer:", answer)
	})
}
