package agent

import (
	"context"
	"encoding/json"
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
	instruction, err := os.ReadFile("internal/agent/tuvi_master_instruction.txt")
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
	if tma.lastResponseId != "" {
		param.PreviousResponseID = openai.String(tma.lastResponseId)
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
		ins, outs, err := tma.tool.HandleToolCalls(response.Output)
		if err != nil {
			return "", err
		}
		if len(outs) == 0 {
			tma.lastResponseId = response.ID
			return response.OutputText(), nil
		}

		log.Trace("[TuviMasterAgent] Tool calls handled successfully", "outs", outs)
		for _, call := range response.Output {
			if call.Type == "reasoning" {
				var reasoningParam responses.ResponseReasoningItemParam
				reasoningFn := call.AsReasoning()
				reasoningParam.ID = reasoningFn.ID
				reasoningParam.Status = reasoningFn.Status
				reasoningParam.Type = reasoningFn.Type
				reasoningParam.Summary = make([]responses.ResponseReasoningItemSummaryParam, 0)

				param.Input.OfInputItemList = append(param.Input.OfInputItemList, responses.ResponseInputItemUnionParam{OfReasoning: &reasoningParam})
			}
		}

		for i, out := range outs {
			var fnParam responses.ResponseFunctionToolCallParam
			fnParam.Name = ins[i].Name
			fnParam.CallID = ins[i].CallID
			fnParam.Arguments = ins[i].Arguments
			fnParam.ID = openai.String(ins[i].ID)
			fnParam.Status = ins[i].Status
			fnParam.Type = ins[i].Type

			param.Input.OfInputItemList = append(param.Input.OfInputItemList, responses.ResponseInputItemUnionParam{OfFunctionCall: &fnParam})
			param.Input.OfInputItemList = append(param.Input.OfInputItemList,
				responses.ResponseInputItemUnionParam{OfFunctionCallOutput: &out})
		}

		log.Trace("[TuviMasterAgent] Tool calls added to input list", "inputList", param.Input.OfInputItemList)

		b, _ := json.MarshalIndent(param, "", "  ")
		log.Trace("payload", "json", string(b))

		// param.PreviousResponseID = openai.String(response.ID)
	}

	return answer, nil
}
