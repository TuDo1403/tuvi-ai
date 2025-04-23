package tool

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"tuvi/internal/tool/chart_inspect/chart"
	"tuvi/internal/tool/datetime"
	"tuvi/internal/tool/lunar_solar"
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
		{OfFunction: &responses.FunctionToolParam{
			Name:        "generate_tuvi_chart",
			Description: openai.String("Generates a Tu Vi chart based on the provided parameters. It converts the date to lunar if the input is solar and returns the chart details. The function handles asking for specific dates and returns the chart details accordingly."),
			Strict:      true,
			Parameters: map[string]any{
				"type": "object",
				"required": []string{
					"mm",
					"hh",
					"dd",
					"MM",
					"yy",
					"isBirthDateSolar",
					"isMale",
					"ddAsking",
					"mmAsking",
					"yyAsking",
					"isAskingDateSolar",
				},
				"properties": map[string]any{
					"mm": map[string]any{
						"type":        "integer",
						"description": "Minute of birth (0-59)",
					},
					"hh": map[string]any{
						"type":        "integer",
						"description": "Hour of birth (0-23)",
					},
					"dd": map[string]any{
						"type":        "integer",
						"description": "Day of birth (1-31)",
					},
					"MM": map[string]any{
						"type":        "integer",
						"description": "Month of birth (1-12)",
					},
					"yy": map[string]any{
						"type":        "integer",
						"description": "Year of birth (4-digit)",
					},
					"isBirthDateSolar": map[string]any{
						"type":        "boolean",
						"description": "Indicates if the birth date is in solar calendar (0: lunar - 1: solar)",
					},
					"isMale": map[string]any{
						"type":        "boolean",
						"description": "Indicates if the person is male or female (0: female - 1: male)",
					},
					"ddAsking": map[string]any{
						"type":        "integer",
						"description": "Day of asking (1-31). Specific date that user wants to ask about whether it is a good day or not. Day of asking is the day that user wants to ask about whether it is a good day or not. It is not the day of birth.",
					},
					"mmAsking": map[string]any{
						"type":        "integer",
						"description": "Month of asking (1-12). Specific month that user wants to ask about whether it is a good month or not. Month of asking is the day that user wants to ask about whether it is a good day or not. It is not the day of birth",
					},
					"yyAsking": map[string]any{
						"type":        "integer",
						"description": "Year of asking (4-digit). Specific year that user wants to ask about whether it is a good year or not. Year of asking is the day that user wants to ask about whether it is a good day or not. It is not the day of birth. If intended to ask about the current year, set `mmAsking` and `ddAsking` to 0. Don't EVER set `mmAsking` and `ddAsking` to 1.",
					},
					"isAskingDateSolar": map[string]any{
						"type":        "boolean",
						"description": "Indicates if the asking date is in solar calendar (0: lunar - 1: solar)",
					},
				},
				"additionalProperties": false,
			},
		},
		}, {
			OfFunction: &responses.FunctionToolParam{
				Name:        "shift_time",
				Description: openai.String("Return a date shifted relative to a reference date"),
				Strict:      true,
				Parameters: map[string]any{
					"type": "object",
					"required": []string{
						"years",
						"months",
						"weeks",
						"days",
						"hours",
						"ref",
						"layout",
					},
					"properties": map[string]any{
						"years":  map[string]any{"type": "integer", "description": "Years to add (negative → past)"},
						"months": map[string]any{"type": "integer"},
						"weeks":  map[string]any{"type": "integer"},
						"days":   map[string]any{"type": "integer"},
						"hours":  map[string]any{"type": "integer"},
						"ref": map[string]any{
							"type":        "string",
							"description": "ISO-8601 reference timestamp; omit for now()",
						},
						"layout": map[string]any{
							"type":        "string",
							"description": "Optional Go time layout for formatted output",
						},
					},
					"additionalProperties": false,
				},
			},
		}}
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
	case "generate_tuvi_chart":
		mm := int(args["mm"].(float64))
		hh := int(args["hh"].(float64))
		dd := int(args["dd"].(float64))
		MM := int(args["MM"].(float64))
		yy := int(args["yy"].(float64))
		isBirthDateSolar, _ := args["isBirthDateSolar"].(bool)
		isMale, _ := args["isMale"].(bool)
		ddAsking := int(args["ddAsking"].(float64))
		mmAsking := int(args["mmAsking"].(float64))
		yyAsking := int(args["yyAsking"].(float64))
		isAskingDateSolar, _ := args["isAskingDateSolar"].(bool)
		log.Debug("[Tool] Processing function call: generate_tuvi_chart", "mm:", mm, "hh:", hh, "dd:", dd, "MM:", MM, "yy:", yy, "isBirthDateSolar:", isBirthDateSolar, "isMale:", isMale, "ddAsking:", ddAsking, "mmAsking:", mmAsking, "yyAsking:", yyAsking, "isAskingDateSolar:", isAskingDateSolar)
		chartDetail, err := t.GenerateTuViChart(mm, hh, dd, MM, yy, isBirthDateSolar, isMale, ddAsking, mmAsking, yyAsking, isAskingDateSolar)
		if err != nil {
			return out, err
		}
		out.CallID = call.CallID
		out.Output = chartDetail
		return out, nil
	case "shift_time":
		argBytes, err := json.Marshal(args)
		if err != nil {
			return out, err
		}
		// Parse the JSON arguments straight into RelativeRequest.
		var raw struct {
			Years, Months, Weeks, Days int
			Hours, Minutes, Seconds    int
			Ref, Layout                string
		}
		if err := json.Unmarshal(argBytes, &raw); err != nil {
			return out, err
		}

		var ref time.Time
		if raw.Ref != "" {
			if t, err := time.Parse(time.RFC3339, raw.Ref); err == nil {
				ref = t
			}
		}

		log.Debug("[Tool] Processing function call: shift_time", "years:", raw.Years, "months:", raw.Months, "weeks:", raw.Weeks, "days:", raw.Days, "hours:", raw.Hours, "ref:", ref, "layout:", raw.Layout)

		date := t.ShiftTime(raw.Years, raw.Months, raw.Weeks, raw.Days, raw.Hours, ref, raw.Layout)
		out.CallID = call.CallID
		out.Output = date
		return out, nil
	default:
		fmt.Printf("Unknown function call: %s\n", call.Name)
	}
	return out, fmt.Errorf("unknown function call: %s", call.Name)
}

func (t *Tool) ShiftTime(years, months, weeks, days, hours int, ref time.Time, layout string) string {
	req := datetime.RelativeRequest{
		Years:  years,
		Months: months,
		Weeks:  weeks,
		Days:   days,
		Hours:  hours,
		Ref:    ref,
		Layout: layout,
	}
	_, date := datetime.Shift(req)
	return date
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

// GenerateTuViChart generates a Tu Vi chart based on the provided parameters.
// It converts the date to lunar if the input is solar and returns the chart details.
// The function also handles asking for specific dates and returns the chart details accordingly.
// The function returns the chart details as a string and an error if any occurs.
// Parameters:
// - mm: Minute of birth (0-59)
// - hh: Hour of birth (0-23)
// - DD: Day of birth (1-31)
// - MM: Month of birth (1-12)
// - YY: Year of birth (4-digit)
// - isBirthDateSolar: Indicates if the birth date is in solar calendar (0: lunar - 1: solar)
// - isMale: Indicates if the person is male or female (0: female - 1: male)
// - ddAsking: Day of asking (1-31). Specific date that user wants to ask about whether it is a good day or not.
// - mmAsking: Month of asking (1-12). Specific month that user wants to ask about whether it is a good month or not.
// - yyAsking: Year of asking (4-digit). Specific year that user wants to ask about whether it is a good year or not.
// - isAskingDateSolar: Indicates if the asking date is in solar calendar (0: lunar - 1: solar)
// If `ddAsking` is provided, `ddAsking`, `mmAsking`, and `yyAsking` must be provided too!
// If `mmAsking` is provided, `ddAsking` and `yyAsking` must be provided too!
func (t *Tool) GenerateTuViChart(mm, hh, DD, MM, YY int, isBirthDateSolar, isMale bool, ddAsking, mmAsking, yyAsking int, isAskingDateSolar bool) (string, error) {
	var chartDetailOnly, askForYear, askForMonth, askForDate bool
	if isBirthDateSolar {
		DD, MM, YY, _ = lunar_solar.SolarToLunar(DD, MM, YY, 7.0)
		log.Debug("[Tool] Converting birth date to lunar", "DD:", DD, "MM:", MM, "YY:", YY)
	}
	if yyAsking == 0 {
		// Assume current year
		yyAsking = time.Now().Year()
		chartDetailOnly = true
	}

	var male int
	if isMale {
		male = 1
	}

	log.Debug("[Tool] Generating Tu Vi chart", "DD:", DD, "MM:", MM, "YY:", YY, "isBirthDateSolar:", isBirthDateSolar, "isMale:", isMale)
	c := chart.NewChart(0, male, 0, hh, mm, DD, MM, YY, yyAsking)

	if ddAsking != 0 || mmAsking != 0 {
		if isAskingDateSolar {
			ddAsking, mmAsking, yyAsking, _ = lunar_solar.SolarToLunar(ddAsking, mmAsking, yyAsking, 7.0)
		}
		if mmAsking != 0 {
			askForMonth = true
		}
		if ddAsking != 0 {
			askForDate = true
		}
	}
	// else {
	// 	// Assume current date
	// 	ddAsking, mmAsking, yyAsking = time.Now().Day(), int(time.Now().Month()), time.Now().Year()
	// 	ddAsking, mmAsking, yyAsking, _ = lunar_solar.SolarToLunar(ddAsking, mmAsking, yyAsking, 7.0)
	// }

	log.Debug("[Tool] Generating Tu Vi chart", "ddAsking:", ddAsking, "mmAsking:", mmAsking, "yyAsking:", yyAsking, "isAskingDateSolar:", isAskingDateSolar)
	cDetail, tvDetail, nvDetail, thDetail, lnDetail, dvDetail := c.GetChartDetailAtSpecificTime(ddAsking, mmAsking, yyAsking)
	log.Trace("[Tool] Chart details", "cDetail", cDetail, "tvDetail", tvDetail, "nvDetail", nvDetail, "thDetail", thDetail, "lnDetail", lnDetail, "dvDetail", dvDetail)

	if chartDetailOnly {
		return cDetail, nil
	}
	if askForYear {
		return util.Join("\n", cDetail, dvDetail, lnDetail, thDetail), nil
	}
	if askForMonth {
		return util.Join("\n", cDetail, dvDetail, lnDetail, thDetail, nvDetail), nil
	}
	if askForDate {
		return util.Join("\n", cDetail, dvDetail, lnDetail, thDetail, nvDetail, tvDetail), nil
	}

	return util.Join("\n", cDetail, dvDetail, lnDetail, thDetail, nvDetail, tvDetail), nil
}
