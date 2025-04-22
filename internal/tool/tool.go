package tool

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"tuvi/internal/util"

	"github.com/ethereum/go-ethereum/log"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
)

type AgentInterface interface {
	ProcessUserQuery(query string) (string, error)
}

type Tool struct {
	agents map[string]AgentInterface
}

var (
	ErrAgentNotFound       = errors.New("agent not found")
	ErrUnknownFunctionCall = errors.New("unknown function call")
)

func NewTool() *Tool {
	return &Tool{
		agents: make(map[string]AgentInterface),
	}
}

func (t *Tool) RegisterAgent(name string, agent AgentInterface) {
	if t.agents == nil {
		t.agents = make(map[string]AgentInterface)
	}
	t.agents[name] = agent
}

func (t *Tool) GetAgent(name string) (AgentInterface, error) {
	agent, exists := t.agents[name]
	if !exists {
		return nil, ErrAgentNotFound
	}
	return agent, nil
}

func (t *Tool) GetTools() []responses.ToolUnionParam {
	tools := []responses.ToolUnionParam{
		{OfFunction: &responses.FunctionToolParam{
			Name:        "speak_to_user",
			Description: openai.String("Prompts the user for an answer to a given question and retrieves their response"),
			Strict:      true,
			Parameters: map[string]any{
				"type":     "object",
				"required": []string{"agent_question"},
				"properties": map[string]any{
					"agent_question": map[string]any{
						"type":        "string",
						"description": "The question posed to the user",
					},
				},
				"additionalProperties": false,
			},
		}},
		{OfFunction: &responses.FunctionToolParam{
			Name:        "look_up_tuvi_knowledge",
			Description: openai.String("Retrieves responses from Tu Vi knowledge agent based on the provided questions."),
			Strict:      true,
			Parameters: map[string]any{
				"type":     "object",
				"required": []string{"questions"},
				"properties": map[string]any{
					"questions": map[string]any{
						"type":        "array",
						"description": "A list of questions to be processed by the Tu Vi knowledge agent.",
						"items": map[string]any{
							"type":        "string",
							"description": "A single question to be answered.",
						},
					},
				},
				"additionalProperties": false,
			},
		}},
	}
	return tools
}

func (t *Tool) HandleToolCalls(calls []responses.ResponseOutputItemUnion) (filteredCalls []responses.ResponseFunctionToolCall, outs []responses.ResponseInputItemFunctionCallOutputParam, err error) {
	var outputs []responses.ResponseInputItemFunctionCallOutputParam
	outputs = make([]responses.ResponseInputItemFunctionCallOutputParam, 0)
	filteredCalls = make([]responses.ResponseFunctionToolCall, 0)
	
	for _, call := range calls {
		if call.Type == "function_call" {
			functionCall := call.AsFunctionCall()
			filteredCalls = append(filteredCalls, functionCall)
			output, err := t.DispatchFunctionCall(functionCall)
			if err != nil {
				return nil, nil, err
			}
			outputs = append(outputs, output)
		} else {
			log.Debug("[Tool] Ignoring non-function call:", "callType", call.Type)
			continue
		}
	}
	return filteredCalls, outputs, nil
}

func (t *Tool) DispatchFunctionCall(call responses.ResponseFunctionToolCall) (responses.ResponseInputItemFunctionCallOutputParam, error) {
	log.Debug("[Tool] Dispatching function call:", "Tool Name", call.Name, "arguments:", call.Arguments)

	var args map[string]any
	err := json.Unmarshal([]byte(call.Arguments), &args)
	if err != nil {
		log.Crit("[Tool] Failed to unmarshal function call arguments", "error", err)
	}

	var out responses.ResponseInputItemFunctionCallOutputParam
	out.Type = "function_call_output"

	switch call.Name {
	case "speak_to_user":
		question := args["agent_question"].(string)
		log.Debug("[Tool] Processing function call: speak_to_user", "question:", question)

		answer, err := t.SpeakToUser(question)
		if err != nil {
			return out, err
		}
		out.CallID = call.CallID
		out.Output = answer

		return out, nil
	case "look_up_tuvi_knowledge":
		questionsInterface, ok := args["questions"].([]any)
		if !ok {
			return out, fmt.Errorf("invalid type for questions")
		}
		questions := make([]string, len(questionsInterface))
		for i, q := range questionsInterface {
			str, ok := q.(string)
			if !ok {
				return out, fmt.Errorf("non-string value found in questions")
			}
			questions[i] = str
		}
		log.Debug("[Tool] Processing function call: look_up_tuvi_knowledge", "questions:", questions)

		responses, err := t.LookUpTuViKnowledge(questions)
		if err != nil {
			return out, err
		}
		out.CallID = call.CallID
		out.Output = util.Join("\n", responses...)

		return out, nil
	default:
		fmt.Printf("Unknown function call: %s\n", call.Name)
	}
	return out, fmt.Errorf("unknown function call: %s", call.Name)
}

func (t *Tool) SpeakToUser(agentQuestion string) (string, error) {
	fmt.Printf("Question: %s\n", agentQuestion)
	fmt.Print("Please enter your answer: ")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	answer := strings.TrimSpace(input)

	return answer, nil
}

func (t *Tool) LookUpTuViKnowledge(questions []string) ([]string, error) {
	responses := make([]string, len(questions))
	agent, exists := t.agents["tuvi_knowledge_agent"]

	if !exists {
		return nil, ErrAgentNotFound
	}

	for i, question := range questions {
		resp, err := agent.ProcessUserQuery(question)
		if err != nil {
			return nil, err
		}
		responses[i] = resp
	}

	return responses, nil
}

// func (t *Tool) SendQueryToAgents(query string, agents []string) ([]string, error) {
// 	responses := make([]string, len(agents))

// 	for i, agentName := range agents {
// 		agent, exists := t.agents[agentName]
// 		if !exists {
// 			return nil, ErrAgentNotFound
// 		}
// 		resp, err := agent.ProcessUserQuery(query)
// 		if err != nil {
// 			return nil, err
// 		}
// 		responses[i] = resp
// 	}

// 	return responses, nil
// }
