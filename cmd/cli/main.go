package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/log"
	"github.com/joho/godotenv"

	"tuvi/internal/agent"
	"tuvi/internal/config"
	"tuvi/internal/tool"
)

func main() {
	// Allow an initial question via -q, but make it optional
	initialQuestion := flag.String("q", "", "`question to ask` (optional; leave blank for interactive mode)")
	flag.Parse()

	// Load centralized configuration
	globalConfig, err := config.LoadConfig()
	if err != nil {
		log.Crit("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Initialize logger
	if err := globalConfig.InitializeLogger(); err != nil {
		log.Crit("Failed to initialize logger", "error", err)
		os.Exit(1)
	}

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Debug("No .env file found, using environment variables", "error", err)
	}

	// Create tool with agents
	_, agentManager, err := createToolWithAgents(globalConfig)
	if err != nil {
		log.Crit("Failed to initialize tool with agents", "error", err)
		os.Exit(1)
	}

	// Ensure proper cleanup
	defer func() {
		log.Info("Cleaning up agents...")
		if err := agentManager.CloseAll(); err != nil {
			log.Error("Error during cleanup", "error", err)
		}
	}()

	// Get master agent for processing queries
	masterAgent, exists := agentManager.GetAgent("tuvi_master_agent")
	if !exists {
		log.Crit("Master agent not found")
		os.Exit(1)
	}

	// Helper to process a question
	ask := func(q string) {
		if strings.TrimSpace(q) == "" {
			return
		}

		log.Debug("Processing question", "question", q)

		// Start streaming consumer
		done := make(chan bool)
		go consumeAgentStreams(masterAgent, done)

		answer, err := masterAgent.ProcessUserQuery(q)

		// Stop streaming consumer
		close(done)

		if err != nil {
			log.Error("Failed to process user query", "error", err, "question", q)

			// Handle different error types
			switch e := err.(type) {
			case *agent.AgentError:
				fmt.Printf("Agent Error: %s\n", e.Error())
			case *agent.TimeoutError:
				fmt.Printf("Timeout Error: %s\n", e.Error())
			case *agent.APIError:
				fmt.Printf("API Error: %s\n", e.Error())
			default:
				fmt.Printf("Error: %s\n", err.Error())
			}
			return
		}

		log.Debug("Question processed successfully", "question", q)
		fmt.Println("\nFinal Answer:", answer)
	}

	// Run once for -q if provided
	if *initialQuestion != "" {
		ask(*initialQuestion)
	}

	// Interactive REPL loop
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\nTuVi CLI - Enter a question (type \"exit\" to quit):")
	for {
		fmt.Print("> ")
		if !scanner.Scan() { // EOF or Ctrl‑D
			fmt.Println("\nBye!")
			return
		}
		line := scanner.Text()
		if strings.EqualFold(strings.TrimSpace(line), "exit") {
			fmt.Println("Bye!")
			return
		}
		ask(line)
	}
}

// consumeAgentStreams consumes and displays streaming output from agents
func consumeAgentStreams(masterAgent agent.Agent, done <-chan bool) {
	// Check if agent supports streaming (has BaseAgent methods)
	type StreamingAgent interface {
		GetStreamChannel() <-chan string
		GetDebugChannel() <-chan string
	}

	streamingAgent, ok := masterAgent.(StreamingAgent)
	if !ok {
		return // Agent doesn't support streaming
	}

	streamCh := streamingAgent.GetStreamChannel()
	debugCh := streamingAgent.GetDebugChannel()

	for {
		select {
		case msg, ok := <-streamCh:
			if ok {
				fmt.Printf("💡 %s\n", msg)
			}
		case debug, ok := <-debugCh:
			if ok {
				log.Debug("Agent debug", "message", debug)
			}
		case <-done:
			// Drain remaining messages
			for {
				select {
				case msg, ok := <-streamCh:
					if ok {
						fmt.Printf("💡 %s\n", msg)
					} else {
						return
					}
				case debug, ok := <-debugCh:
					if ok {
						log.Debug("Agent debug", "message", debug)
					}
				default:
					return
				}
			}
		}
	}
}

func createToolWithAgents(globalConfig *config.Config) (*tool.Tool, *agent.AgentManager, error) {
	// Get OpenAI API keys
	apiKey := globalConfig.OpenAIAPIKey
	if apiKey == "" {
		return nil, nil, fmt.Errorf("OPENAI_API_KEY not set")
	}

	semanticAPIKey := globalConfig.SemanticSearchAPIKey
	if semanticAPIKey == "" {
		return nil, nil, fmt.Errorf("SEMANTIC_SEARCH_API_KEY not set")
	}

	// Create OpenAI clients
	ctx := context.Background()
	clients, err := agent.CreateOpenAIClients(apiKey, semanticAPIKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create OpenAI clients: %w", err)
	}

	// Create tool with centralized config
	t := tool.NewTool(globalConfig)

	// Create agent factory and manager
	factory := agent.NewAgentFactoryWithClients(ctx, &clients.Default, &clients.Semantic, t, globalConfig)
	manager := agent.NewAgentManager(factory)

	// Create knowledge agent configuration with custom max return output for CLI
	knowledgeConfig := &agent.AgentConfig{
		Name:             "tuvi_knowledge_agent",
		Type:             agent.AgentTypeKnowledge,
		Model:            globalConfig.KnowledgeModel,
		VectorStoreID:    globalConfig.VectorStoreID,
		MaxOutputTokens:  int64(globalConfig.KnowledgeMaxTokens),
		MaxReturnOutput:  20, // Override default for CLI usage
		Timeout:          globalConfig.KnowledgeTimeout,
		ShouldSynthesize: true,
	}

	err = manager.CreateAndRegisterAgent("tuvi_knowledge_agent", knowledgeConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create knowledge agent: %w", err)
	}

	// Create master agent configuration
	masterConfig := &agent.AgentConfig{
		Name:            "tuvi_master_agent",
		Type:            agent.AgentTypeMaster,
		Model:           globalConfig.MasterModel,
		MaxOutputTokens: int64(globalConfig.MasterMaxTokens),

		Timeout: globalConfig.MasterTimeout,
	}

	mstAgent, err := factory.CreateAgent(masterConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create master agent: %w", err)
	}

	// Register master agent with manager for cleanup
	err = manager.RegisterAgent("tuvi_master_agent", mstAgent)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to register master agent with manager: %w", err)
	}

	// Get knowledge agent and register with tool
	knlAgent, exists := manager.GetAgent("tuvi_knowledge_agent")
	if !exists {
		return nil, nil, fmt.Errorf("knowledge agent not found in manager")
	}

	// Register agents with tool
	t.RegisterAgent("tuvi_knowledge_agent", knlAgent)
	t.RegisterAgent("tuvi_master_agent", mstAgent)

	log.Info("Agents initialized successfully",
		"knowledgeAgent", knlAgent.GetName(),
		"masterAgent", mstAgent.GetName())

	return t, manager, nil
}
