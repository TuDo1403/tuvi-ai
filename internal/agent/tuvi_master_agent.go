package agent

import (
	"context"
	"os"
	"tuvi/internal/tool"

	"github.com/ethereum/go-ethereum/log"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/responses"
)

type TuviMasterAgent struct {
	Agent
	instruction param.Opt[string]
}

func NewTuviMasterAgent(client *openai.Client, ctx context.Context, tool *tool.Tool, model string, maxOutputTokens int) *TuviMasterAgent {
	instruction, err := os.ReadFile("../internal/agent/tuvi_master_instruction.txt")
	if err != nil {
		log.Crit("Failed to read instruction file", "err", err)
	}
	return &TuviMasterAgent{
		Agent:       *NewAgent(ctx, client, tool, "tuvi_master_agent", make(chan string), false, model, ""),
		instruction: openai.String(string(instruction)),
	}
}

func (tma *TuviMasterAgent) ProcessUserQuery(query string) (string, error) {
	loop := true
	var param responses.ResponseNewParams
	var answer string

	param.Store = openai.Bool(true)
	param.Instructions = tma.instruction
	msg := responses.EasyInputMessageParam{
		Role:    "user",
		Content: responses.EasyInputMessageContentUnionParam{OfString: openai.String(query)},
	}
	param.Input.OfInputItemList = append(param.Input.OfInputItemList, responses.ResponseInputItemUnionParam{OfMessage: &msg})
	param.Tools = tma.tool.GetTools()
	param.ToolChoice = responses.ResponseNewParamsToolChoiceUnion{
		OfToolChoiceMode: openai.Opt(responses.ToolChoiceOptionsAuto),
	}
	param.Model = tma.model
	param.Reasoning = openai.ReasoningParam{
		Effort: openai.ReasoningEffortMedium,
		// GenerateSummary: openai.ReasoningGenerateSummaryConcise,
	}
	iteration := 0

	for loop {
		iteration++
		log.Debug("[TuviMasterAgent]", "Iteration:", iteration)

		response, err := tma.client.Responses.New(tma.ctx, param)
		if err != nil {
			return "", err
		}

		if response == nil {
			return "", err
		}

		// Handle tool calls
		log.Debug("[TuviMasterAgent] Handling tool calls")
		ins, outs, err := tma.tool.HandleToolCalls(response.Output)
		if err != nil {
			return "", err
		}
		if len(outs) == 0 {
			return response.OutputText(), nil
		}

		log.Debug("[TuviMasterAgent] Tool calls handled successfully", "outs", outs)

		// for _, call := range response.Output {
		// 	switch call.Type {
		// 	case "function_call":
		// 		functionCall := call.AsFunctionCall().ToParam()
		// 		param.Input.OfInputItemList = append(param.Input.OfInputItemList, responses.ResponseInputItemUnionParam{OfFunctionCall: &functionCall})
		// 	case "reasoning":
		// 		reasoning := call.AsReasoning().ToParam()
		// 		param.Input.OfInputItemList = append(param.Input.OfInputItemList, responses.ResponseInputItemUnionParam{OfReasoning: &reasoning})
		// 	}

		// }

		for i, out := range outs {
			fn := ins[i].ToParam()

			param.Input.OfInputItemList = append(param.Input.OfInputItemList, responses.ResponseInputItemUnionParam{OfFunctionCall: &fn})
			param.Input.OfInputItemList = append(param.Input.OfInputItemList,
				responses.ResponseInputItemUnionParam{OfFunctionCallOutput: &out})
		}

		param.PreviousResponseID = openai.String(response.ID)
	}

	return answer, nil
}
