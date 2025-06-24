package tool

import (
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
)

// GetTools returns the available tool definitions for the OpenAI API
func GetTools() []responses.ToolUnionParam {
	return []responses.ToolUnionParam{
		{OfFunction: &responses.FunctionToolParam{
			Name:        "speak_to_user",
			Description: openai.String("Prompts the user for an answer to a given question and retrieves their response"),
			Strict:      openai.Bool(true),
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
			Description: openai.String("Retrieves a response from the Tu Vi knowledge agent for the provided question."),
			Strict:      openai.Bool(true),
			Parameters: map[string]any{
				"type":     "object",
				"required": []string{"question"},
				"properties": map[string]any{
					"question": map[string]any{
						"type":        "string",
						"description": "A single question to be processed by the Tu Vi knowledge agent.",
					},
				},
				"additionalProperties": false,
			},
		}},
		{OfFunction: &responses.FunctionToolParam{
			Name:        "generate_tuvi_chart",
			Description: openai.String("Generates a Tu Vi chart based on the provided parameters. It converts the date to lunar if the input is solar and returns the chart details. The function handles asking for specific dates and returns the chart details accordingly."),
			Strict:      openai.Bool(true),
			Parameters: map[string]any{
				"type":     "object",
				"required": []string{"mm", "hh", "dd", "MM", "yy", "isBirthDateSolar", "isMale", "ddAsking", "mmAsking", "yyAsking", "isAskingDateSolar"},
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
						"description": "Indicates if the birth date is in solar calendar",
					},
					"isMale": map[string]any{
						"type":        "boolean",
						"description": "Indicates if the person is male",
					},
					"ddAsking": map[string]any{
						"type":        "integer",
						"description": "Day of asking (1-31). The specific day to evaluate.",
					},
					"mmAsking": map[string]any{
						"type":        "integer",
						"description": "Month of asking (1-12). The specific month to evaluate.",
					},
					"yyAsking": map[string]any{
						"type":        "integer",
						"description": "Year of asking (4-digit). The specific year to evaluate.",
					},
					"isAskingDateSolar": map[string]any{
						"type":        "boolean",
						"description": "Indicates if the asking date is in solar calendar",
					},
				},
				"additionalProperties": false,
			},
		}},
		{OfFunction: &responses.FunctionToolParam{
			Name:        "shift_time",
			Description: openai.String("Return a date shifted relative to a reference date"),
			Strict:      openai.Bool(true),
			Parameters: map[string]any{
				"type":     "object",
				"required": []string{"years", "months", "weeks", "days", "hours", "ref", "layout"},
				"properties": map[string]any{
					"years": map[string]any{
						"type":        "integer",
						"description": "Years to add (negative → past)",
					},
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
		}},
	}
}
