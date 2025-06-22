package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"tuvi/internal/agent"
	"tuvi/internal/tool"

	"github.com/ethereum/go-ethereum/log"
	"github.com/joho/godotenv"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

func main() {
	// Allow an initial question via -q, but make it optional
	initialQuestion := flag.String("q", "", "`question to ask` (optional; leave blank for interactive mode)")
	flag.Parse()

	/* ───── logging ───── */
	logger := log.NewLogger(log.NewTerminalHandlerWithLevel(os.Stdout, log.LevelDebug, true))
	log.SetDefault(logger)

	/* ───── env + OpenAI client ───── */
	cwd, _ := os.Getwd()
	fmt.Println("Current working directory:", cwd)

	if err := godotenv.Load(); err != nil {
		fmt.Println("Failed to load .env file:", err)
	}

	apiKey, ok := os.LookupEnv("OPENAI_API_KEY")
	if !ok {
		fmt.Println("OPENAI_API_KEY not set in environment variables")
		return
	}
	semanticApiKey, ok := os.LookupEnv("SEMANTIC_SEARCH_API_KEY")
	if !ok {
		fmt.Println("SEMANTIC_SEARCH_API_KEY not set in environment variables")
		return
	}
	
	client := openai.NewClient(option.WithAPIKey(apiKey))
	semanticClient := openai.NewClient(option.WithAPIKey(semanticApiKey))
	ctx := context.Background()

	/* ───── agents + tool registry ───── */
	t := tool.NewTool()
	knlAgent := agent.NewTuviKnowledgeAgent(&semanticClient, ctx, t, "vs_6803b810c2ec8191a0f2ae8d5477657f", "gpt-4.1-nano", 50_000, 1000, false)
	mstAgent := agent.NewTuviMasterAgent(&client, ctx, t, "o4-mini", 50_000)

	t.RegisterAgent("tuvi_knowledge_agent", knlAgent)
	t.RegisterAgent("tuvi_master_agent", mstAgent)

	/* ───── helper to process a question ───── */
	ask := func(q string) {
		if strings.TrimSpace(q) == "" {
			return
		}
		answer, err := mstAgent.ProcessUserQuery(q)
		if err != nil {
			log.Error("Failed to process user query", "err", err)
			return
		}
		fmt.Println("Answer:", answer)
	}

	/* ───── run once for -q if provided ───── */
	if *initialQuestion != "" {
		ask(*initialQuestion)
	}

	/* ───── interactive REPL loop ───── */
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\nEnter a question (type \"exit\" to quit):")
	for {
		fmt.Print("> ")
		if !scanner.Scan() { // EOF or Ctrl‑D
			fmt.Println("\nbye!")
			return
		}
		line := scanner.Text()
		if strings.EqualFold(strings.TrimSpace(line), "exit") {
			fmt.Println("bye!")
			return
		}
		ask(line)
	}
}
