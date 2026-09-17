package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"tuvi/internal/core/convention"

	"github.com/stretchr/testify/require"
)

func TestHandleJSONRPCToolsList(t *testing.T) {
	srv := New(convention.CohocVNReference())
	res := srv.Handle(context.Background(), Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/list"})

	require.Nil(t, res.Error)
	encoded, err := json.Marshal(res.Result)
	require.NoError(t, err)
	require.Contains(t, string(encoded), "chart.get")
}

func TestHandleInitializeEchoesProtocolAndToolCapability(t *testing.T) {
	srv := New(convention.CohocVNReference())
	res := srv.Handle(context.Background(), Request{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`0`),
		Method:  "initialize",
		Params:  json.RawMessage(`{"protocolVersion":"2025-11-25"}`),
	})

	require.Nil(t, res.Error)
	result := res.Result.(map[string]any)
	require.Equal(t, "2025-11-25", result["protocolVersion"])
	capabilities := result["capabilities"].(map[string]any)
	tools := capabilities["tools"].(map[string]any)
	require.Equal(t, false, tools["listChanged"])
}

func TestChartIDFallsBackToBirthArgsWhenRepositoryUnavailable(t *testing.T) {
	srv := New(convention.CohocVNReference())
	args := birthArgs()
	args["chart_id"] = "missing-chart"

	result, err := srv.CallTool(context.Background(), "overview.get", args)

	require.NoError(t, err)
	require.False(t, result.IsError)
	require.Contains(t, result.Content[0].Text, "role_index")
}

func TestServeIgnoresInitializedNotification(t *testing.T) {
	srv := New(convention.CohocVNReference())
	input := bytes.NewBufferString(
		mcpFrame(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`) +
			mcpFrame(`{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`) +
			mcpFrame(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`),
	)
	var output bytes.Buffer

	require.NoError(t, srv.Serve(context.Background(), input, &output))
	text := output.String()
	require.Contains(t, text, `"id":1`)
	require.Contains(t, text, `"id":2`)
	require.Contains(t, text, "chart.get")
	require.NotContains(t, text, "method not found")
}

func TestServeRespondsWithLineDelimitedFrames(t *testing.T) {
	srv := New(convention.CohocVNReference())
	input := bytes.NewBufferString(
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}` + "\n" +
			`{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}` + "\n" +
			`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}` + "\n",
	)
	var output bytes.Buffer

	require.NoError(t, srv.Serve(context.Background(), input, &output))
	text := output.String()
	require.NotContains(t, text, "Content-Length")
	require.Contains(t, text, `"id":1`)
	require.Contains(t, text, `"id":2`)
	require.Contains(t, text, "chart.get")
	require.NotContains(t, text, "method not found")
}
