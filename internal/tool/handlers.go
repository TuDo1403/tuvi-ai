package tool

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"tuvi/internal/tool/chart"
	"tuvi/internal/tool/datetime"
	"tuvi/internal/tool/lunar_solar"
	"tuvi/internal/util"

	"github.com/openai/openai-go/responses"
)

// toolCallResult holds the result of a single tool call execution
type toolCallResult struct {
	index  int
	call   responses.ResponseFunctionToolCall
	output responses.ResponseInputItemFunctionCallOutputParam
	err    error
}

// HandleToolCalls processes multiple tool calls in parallel and returns filtered calls and outputs
func (t *Tool) HandleToolCalls(calls []responses.ResponseOutputItemUnion) ([]responses.ResponseFunctionToolCall, []responses.ResponseInputItemFunctionCallOutputParam, error) {
	// Filter function calls
	var functionCalls []responses.ResponseFunctionToolCall
	var callIndices []int

	for i, call := range calls {
		if call.Type == "function_call" {
			functionCall := call.AsFunctionCall()
			functionCalls = append(functionCalls, functionCall)
			callIndices = append(callIndices, i)
		}
	}

	if len(functionCalls) == 0 {
		return nil, nil, nil
	}

	t.logger.Info("Processing tool calls in parallel", "count", len(functionCalls), "maxParallel", t.config.MaxParallelToolCalls)

	// Process calls in parallel
	results, err := t.executeToolCallsInParallel(functionCalls)
	if err != nil {
		return nil, nil, err
	}

	// Extract outputs and filtered calls in original order
	var outputs []responses.ResponseInputItemFunctionCallOutputParam
	var filteredCalls []responses.ResponseFunctionToolCall

	for _, result := range results {
		if result.err != nil {
			return nil, nil, fmt.Errorf("tool call %d failed: %w", result.index, result.err)
		}
		filteredCalls = append(filteredCalls, result.call)
		outputs = append(outputs, result.output)
	}

	t.logger.Debug("All tool calls completed successfully", "count", len(outputs))
	return filteredCalls, outputs, nil
}

// executeToolCallsInParallel executes tool calls concurrently with proper coordination
func (t *Tool) executeToolCallsInParallel(calls []responses.ResponseFunctionToolCall) ([]toolCallResult, error) {
	numCalls := len(calls)
	if numCalls == 0 {
		return nil, nil
	}

	// Limit concurrent execution
	maxParallel := t.config.MaxParallelToolCalls
	if maxParallel <= 0 {
		maxParallel = 1 // Fallback to sequential execution
	}
	if numCalls < maxParallel {
		maxParallel = numCalls
	}

	// Create channels for coordination
	semaphore := make(chan struct{}, maxParallel)
	results := make([]toolCallResult, numCalls)

	var wg sync.WaitGroup
	var mu sync.Mutex

	t.logger.Debug("Starting parallel tool execution", "totalCalls", numCalls, "maxParallel", maxParallel)

	// Execute calls in parallel
	for i, call := range calls {
		wg.Add(1)
		go func(index int, functionCall responses.ResponseFunctionToolCall) {
			defer wg.Done()

			// Acquire semaphore slot
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			t.logger.Trace("Starting tool call execution", "index", index, "toolName", functionCall.Name, "callID", functionCall.CallID)

			// Create context with timeout for individual tool call
			ctx, cancel := context.WithTimeout(context.Background(), t.config.ToolCallTimeout)
			defer cancel()

			// Execute the tool call
			output, err := t.dispatchFunctionCallWithContext(ctx, functionCall)

			// Store result
			mu.Lock()
			results[index] = toolCallResult{
				index:  index,
				call:   functionCall,
				output: output,
				err:    err,
			}
			mu.Unlock()

			if err != nil {
				t.logger.Error("Tool call execution failed", "index", index, "toolName", functionCall.Name, "error", err)
			} else {
				t.logger.Debug("Tool call execution completed", "index", index, "toolName", functionCall.Name, "callID", functionCall.CallID)
			}
		}(i, call)
	}

	// Wait for all goroutines to complete
	wg.Wait()

	t.logger.Debug("Parallel tool execution completed", "totalCalls", numCalls)
	return results, nil
}

// dispatchFunctionCallWithContext routes function calls to appropriate handlers with context
func (t *Tool) dispatchFunctionCallWithContext(ctx context.Context, call responses.ResponseFunctionToolCall) (responses.ResponseInputItemFunctionCallOutputParam, error) {
	// Create a channel to receive the result
	resultCh := make(chan struct {
		output responses.ResponseInputItemFunctionCallOutputParam
		err    error
	}, 1)

	// Execute the call in a goroutine to handle context cancellation
	go func() {
		output, err := t.dispatchFunctionCall(call)
		resultCh <- struct {
			output responses.ResponseInputItemFunctionCallOutputParam
			err    error
		}{output, err}
	}()

	// Wait for either completion or context cancellation
	select {
	case result := <-resultCh:
		return result.output, result.err
	case <-ctx.Done():
		return responses.ResponseInputItemFunctionCallOutputParam{}, ctx.Err()
	}
}

// dispatchFunctionCall routes function calls to appropriate handlers
func (t *Tool) dispatchFunctionCall(call responses.ResponseFunctionToolCall) (responses.ResponseInputItemFunctionCallOutputParam, error) {
	// Dispatching function call

	var args map[string]any
	if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
		t.logger.Crit("Failed to unmarshal function call arguments", "error", err)
		return responses.ResponseInputItemFunctionCallOutputParam{}, err
	}

	var output responses.ResponseInputItemFunctionCallOutputParam
	output.Type = "function_call_output"
	output.CallID = call.CallID

	switch call.Name {
	case "speak_to_user":
		result, err := t.handleSpeakToUser(args)
		if err != nil {
			return output, err
		}
		output.Output = result
		t.logger.Debug("Speaking to user", "args", args, "result", result)

	case "look_up_tuvi_knowledge":
		result, err := t.handleLookUpAstrologyKnowledge(args)
		if err != nil {
			return output, err
		}
		output.Output = result
		t.logger.Debug("Looking up astrology knowledge", "args", args, "result", result)

	case "generate_tuvi_chart":
		result, err := t.handleGenerateAstrologyChart(args)
		if err != nil {
			return output, err
		}
		output.Output = result
		t.logger.Debug("Generating astrology chart", "args", args, "result", result)

	case "shift_time":
		result, err := t.handleShiftTime(args)
		if err != nil {
			return output, err
		}
		output.Output = result
		t.logger.Debug("Shifting time", "args", args, "result", result)

	default:
		return output, fmt.Errorf("unknown function call: %s", call.Name)
	}

	return output, nil
}

// handleSpeakToUser processes user interaction requests
func (t *Tool) handleSpeakToUser(args map[string]any) (string, error) {
	question, ok := args["agent_question"].(string)
	if !ok {
		return "", fmt.Errorf("invalid type for agent_question")
	}

	// Processing speak_to_user request
	return t.speakToUser(question)
}

// handleLookUpAstrologyKnowledge processes knowledge lookup requests
func (t *Tool) handleLookUpAstrologyKnowledge(args map[string]any) (string, error) {
	question, ok := args["question"].(string)
	if !ok {
		return "", fmt.Errorf("invalid type for question")
	}

	// Processing knowledge lookup request
	return t.lookUpAstrologyKnowledge(question)
}

// handleGenerateAstrologyChart processes chart generation requests
func (t *Tool) handleGenerateAstrologyChart(args map[string]any) (string, error) {
	params, err := t.parseAstrologyChartParams(args)
	if err != nil {
		return "", err
	}

	// Processing chart generation request
	return t.generateAstrologyChart(params)
}

// handleShiftTime processes time shifting requests
func (t *Tool) handleShiftTime(args map[string]any) (string, error) {
	params, err := t.parseTimeShiftParams(args)
	if err != nil {
		return "", err
	}

	// Processing time shift request
	return t.shiftTime(params), nil
}

// parseAstrologyChartParams converts raw arguments to structured TuViChartParams
func (t *Tool) parseAstrologyChartParams(args map[string]any) (TuViChartParams, error) {
	var params TuViChartParams

	// Parse birth date parameters
	params.Birth.Minute = int(args["mm"].(float64))
	params.Birth.Hour = int(args["hh"].(float64))
	params.Birth.Day = int(args["dd"].(float64))
	params.Birth.Month = int(args["MM"].(float64))
	params.Birth.Year = int(args["yy"].(float64))
	params.Birth.IsSolar = args["isBirthDateSolar"].(bool)

	// Parse query date parameters
	params.Query.Day = int(args["ddAsking"].(float64))
	params.Query.Month = int(args["mmAsking"].(float64))
	params.Query.Year = int(args["yyAsking"].(float64))
	params.Query.IsSolar = args["isAskingDateSolar"].(bool)

	// Parse gender
	params.IsMale = args["isMale"].(bool)

	return params, nil
}

// parseTimeShiftParams converts raw arguments to structured TimeShiftParams
func (t *Tool) parseTimeShiftParams(args map[string]any) (TimeShiftParams, error) {
	argBytes, err := json.Marshal(args)
	if err != nil {
		return TimeShiftParams{}, err
	}

	var raw struct {
		Years, Months, Weeks, Days int
		Hours, Minutes, Seconds    int
		Ref, Layout                string
	}

	if err := json.Unmarshal(argBytes, &raw); err != nil {
		return TimeShiftParams{}, err
	}

	var params TimeShiftParams
	params.Years = raw.Years
	params.Months = raw.Months
	params.Weeks = raw.Weeks
	params.Days = raw.Days
	params.Hours = raw.Hours
	params.Layout = raw.Layout

	if raw.Ref != "" {
		if refTime, err := time.Parse(time.RFC3339, raw.Ref); err == nil {
			params.RefTime = refTime
		}
	}

	return params, nil
}

// speakToUser handles user interaction
func (t *Tool) speakToUser(question string) (string, error) {
	fmt.Printf("Question: %s\n", question)
	fmt.Print("Please enter your answer: ")

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(input), nil
}

// lookUpAstrologyKnowledge queries the astrology knowledge agent
func (t *Tool) lookUpAstrologyKnowledge(question string) (string, error) {
	agent, exists := t.agents["tuvi_knowledge_agent"]
	if !exists {
		return "", ErrAgentNotFound
	}

	response, err := agent.ProcessUserQuery(question)
	if err != nil {
		t.logger.Error("Failed to process user query", "error", err)
		return "", err
	}

	return response, nil
}

// generateAstrologyChart creates an astrology chart based on the provided parameters
func (t *Tool) generateAstrologyChart(params TuViChartParams) (string, error) {
	// Convert birth date to lunar if needed
	birthDay, birthMonth, birthYear := params.Birth.Day, params.Birth.Month, params.Birth.Year
	if params.Birth.IsSolar {
		birthDay, birthMonth, birthYear, _ = lunar_solar.SolarToLunar(birthDay, birthMonth, birthYear, 7.0)
		t.logger.Debug("Converting birth date to lunar", "day", birthDay, "month", birthMonth, "year", birthYear)
	}

	// Handle query date
	queryDay, queryMonth, queryYear := params.Query.Day, params.Query.Month, params.Query.Year
	if queryYear == 0 {
		queryYear = time.Now().Year()
	}

	// Convert query date to lunar if needed
	if (queryDay != 0 || queryMonth != 0) && params.Query.IsSolar {
		queryDay, queryMonth, queryYear, _ = lunar_solar.SolarToLunar(queryDay, queryMonth, queryYear, 7.0)
	}

	// Generate chart using the new clean service
	male := 0
	if params.IsMale {
		male = 1
	}

	t.logger.Debug("Generating TuVi chart",
		"birthDay", birthDay, "birthMonth", birthMonth, "birthYear", birthYear,
		"queryDay", queryDay, "queryMonth", queryMonth, "queryYear", queryYear,
		"isMale", params.IsMale)

	service := chart.NewService(t.config)

	// Create UserInfo from parameters
	earthlyBranch, _ := chart.GetEarthlyBranchFromHourAndMinute(params.Birth.Hour, params.Birth.Minute)
	userInfo := chart.UserInfo{
		Solar:         0, // Assuming lunar calendar
		Male:          male,
		EarthlyBranch: earthlyBranch, // EarthlyBranch hour
		Hour:          params.Birth.Hour,
		Minute:        params.Birth.Minute,
		Day:           birthDay,
		Month:         birthMonth,
		Year:          birthYear,
		TargetYear:    queryYear,
	}

	chartData, err := service.GenerateChart(context.Background(), userInfo)
	if err != nil {
		return "", fmt.Errorf("failed to generate chart: %w", err)
	}

	// Get chart details using the new analysis method
	chartDetails, err := service.AnalyzeChart(chartData)
	if err != nil {
		return "", fmt.Errorf("failed to analyze chart: %w", err)
	}

	// Extract details for compatibility
	chartDetail := chartDetails.ChartDetail
	dailyPeriodDetail := chartDetails.DailyPeriodDetail
	monthlyPeriodDetail := chartDetails.MonthlyPeriodDetail
	yearlyPeriodDetail := chartDetails.YearlyPeriodDetail
	flowingYearDetail := chartDetails.FlowingYearDetail
	decadePeriodDetail := chartDetails.DecadePeriodDetail

	t.logger.Debug("Chart details", "chartDetail", chartDetail)

	t.logger.Trace("[Tool] Chart details", "chartDetail", chartDetail, "dailyPeriodDetail", dailyPeriodDetail,
		"monthlyPeriodDetail", monthlyPeriodDetail, "yearlyPeriodDetail", yearlyPeriodDetail,
		"flowingYearDetail", flowingYearDetail, "decadePeriodDetail", decadePeriodDetail)

	// Determine what to include based on query specificity
	if queryDay != 0 {
		// Asking for specific date - include all details
		return util.Join("\n", chartDetail, decadePeriodDetail, flowingYearDetail, yearlyPeriodDetail, monthlyPeriodDetail, dailyPeriodDetail), nil
	}
	if queryMonth != 0 {
		// Asking for specific month - exclude daily details
		return util.Join("\n", chartDetail, decadePeriodDetail, flowingYearDetail, yearlyPeriodDetail, monthlyPeriodDetail), nil
	}
	if params.Query.Day == 0 && params.Query.Month == 0 {
		// Chart only - just the basic chart
		return chartDetail, nil
	}

	// Default - include all details
	return util.Join("\n", chartDetail, decadePeriodDetail, flowingYearDetail, yearlyPeriodDetail, monthlyPeriodDetail, dailyPeriodDetail), nil
}

// shiftTime performs time shifting operations
func (t *Tool) shiftTime(params TimeShiftParams) string {
	req := datetime.RelativeRequest{
		Years:  params.Years,
		Months: params.Months,
		Weeks:  params.Weeks,
		Days:   params.Days,
		Hours:  params.Hours,
		Ref:    params.RefTime,
		Layout: params.Layout,
	}

	_, date := datetime.Shift(req)
	return date
}
