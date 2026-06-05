package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"tuvi/internal/core/project"
)

const (
	AnalysisStatusDraft = "draft"
	AnalysisStatusFinal = "final"
)

// AnalysisRepository stores reusable analysis sections and per-chart links.
type AnalysisRepository interface {
	UpsertAnalysis(context.Context, AnalysisInput) (AnalysisSection, error)
	GetAnalysis(context.Context, AnalysisQuery) ([]AnalysisSection, error)
	GetAnalysisBySignature(context.Context, string) (AnalysisSection, bool, error)
}

// AnalysisRef points a generated section back to chart, graph, rule, or knowledge evidence.
type AnalysisRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// AnalysisInput is the write shape for one durable entity-scoped analysis section.
type AnalysisInput struct {
	Signature  string            `json:"signature"`
	ChartID    string            `json:"chart_id"`
	EntityAddr string            `json:"entity_addr"`
	Scope      string            `json:"scope"`
	Time       project.TimeCoord `json:"time"`
	Locale     string            `json:"locale"`
	Model      string            `json:"model"`
	Title      string            `json:"title"`
	Markdown   string            `json:"markdown"`
	Refs       []AnalysisRef     `json:"refs"`
	Trace      json.RawMessage   `json:"trace"`
	Status     string            `json:"status"`
}

// AnalysisSection is a stored entity-scoped analysis section.
type AnalysisSection struct {
	Signature  string            `json:"signature"`
	ChartID    string            `json:"chart_id"`
	EntityAddr string            `json:"entity_addr"`
	Scope      string            `json:"scope"`
	Time       project.TimeCoord `json:"time"`
	Locale     string            `json:"locale"`
	Model      string            `json:"model"`
	Title      string            `json:"title"`
	Markdown   string            `json:"markdown"`
	Refs       []AnalysisRef     `json:"refs"`
	Trace      json.RawMessage   `json:"trace"`
	Status     string            `json:"status"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

// AnalysisQuery filters sections for a chart and optional entity/scope/time coordinates.
type AnalysisQuery struct {
	ChartID    string
	EntityAddr string
	Scope      string
	Time       project.TimeCoord
	Status     string
}

// AnalysisSignatureInput is the deterministic signature material for content-addressed analysis.
type AnalysisSignatureInput struct {
	ChartID       string            `json:"chart_id"`
	EntityAddr    string            `json:"entity_addr"`
	Scope         string            `json:"scope"`
	Time          project.TimeCoord `json:"time"`
	Locale        string            `json:"locale"`
	ConventionRev string            `json:"convention_rev"`
	EngineVersion string            `json:"engine_ver"`
	PromptVersion string            `json:"prompt_ver"`
	Model         string            `json:"model"`
	GraphHash     string            `json:"graph_hash"`
	Extra         map[string]string `json:"extra,omitempty"`
}

// AnalysisSignature returns a stable hex SHA-256 over the signature input.
func AnalysisSignature(input AnalysisSignatureInput) string {
	data, _ := json.Marshal(input)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func normalizeAnalysisInput(input AnalysisInput) (AnalysisInput, error) {
	input.Signature = strings.TrimSpace(sanitizeAnalysisString(input.Signature))
	input.ChartID = strings.TrimSpace(sanitizeAnalysisString(input.ChartID))
	input.EntityAddr = strings.TrimSpace(sanitizeAnalysisString(input.EntityAddr))
	input.Scope = strings.TrimSpace(sanitizeAnalysisString(input.Scope))
	input.Locale = strings.TrimSpace(sanitizeAnalysisString(input.Locale))
	input.Model = strings.TrimSpace(sanitizeAnalysisString(input.Model))
	input.Title = strings.TrimSpace(sanitizeAnalysisString(input.Title))
	input.Markdown = sanitizeAnalysisString(input.Markdown)
	input.Status = strings.TrimSpace(sanitizeAnalysisString(input.Status))
	for i := range input.Refs {
		input.Refs[i].Kind = sanitizeAnalysisString(input.Refs[i].Kind)
		input.Refs[i].ID = sanitizeAnalysisString(input.Refs[i].ID)
	}
	if input.Signature == "" {
		return AnalysisInput{}, fmt.Errorf("store: analysis signature is required")
	}
	if input.ChartID == "" {
		return AnalysisInput{}, fmt.Errorf("store: chart_id is required")
	}
	if input.EntityAddr == "" {
		return AnalysisInput{}, fmt.Errorf("store: entity_addr is required")
	}
	if input.Scope == "" {
		return AnalysisInput{}, fmt.Errorf("store: scope is required")
	}
	if input.Locale == "" {
		input.Locale = "vi"
	}
	if input.Status == "" {
		input.Status = AnalysisStatusDraft
	}
	if input.Status != AnalysisStatusDraft && input.Status != AnalysisStatusFinal {
		return AnalysisInput{}, fmt.Errorf("store: unsupported analysis status %q", input.Status)
	}
	if len(input.Trace) == 0 {
		input.Trace = json.RawMessage(`{}`)
	} else {
		input.Trace = sanitizeAnalysisTrace(input.Trace)
	}
	if input.Refs == nil {
		input.Refs = []AnalysisRef{}
	}
	return input, nil
}

func sanitizeAnalysisString(value string) string {
	return strings.ReplaceAll(value, "\x00", "")
}

func sanitizeAnalysisTrace(raw json.RawMessage) json.RawMessage {
	cleaned := bytes.ReplaceAll(raw, []byte{0}, nil)
	if len(bytes.TrimSpace(cleaned)) == 0 {
		return json.RawMessage(`{}`)
	}
	var value any
	if err := json.Unmarshal(cleaned, &value); err != nil {
		return json.RawMessage(cleaned)
	}
	encoded, err := json.Marshal(sanitizeAnalysisJSON(value))
	if err != nil {
		return json.RawMessage(cleaned)
	}
	return encoded
}

func sanitizeAnalysisJSON(value any) any {
	switch typed := value.(type) {
	case string:
		return sanitizeAnalysisString(typed)
	case []any:
		for i := range typed {
			typed[i] = sanitizeAnalysisJSON(typed[i])
		}
		return typed
	case map[string]any:
		cleaned := make(map[string]any, len(typed))
		for key, item := range typed {
			cleaned[sanitizeAnalysisString(key)] = sanitizeAnalysisJSON(item)
		}
		return cleaned
	default:
		return typed
	}
}

func analysisSectionFromInput(input AnalysisInput, createdAt, updatedAt time.Time) AnalysisSection {
	return AnalysisSection{
		Signature:  input.Signature,
		ChartID:    input.ChartID,
		EntityAddr: input.EntityAddr,
		Scope:      input.Scope,
		Time:       input.Time,
		Locale:     input.Locale,
		Model:      input.Model,
		Title:      input.Title,
		Markdown:   input.Markdown,
		Refs:       append([]AnalysisRef(nil), input.Refs...),
		Trace:      append(json.RawMessage(nil), input.Trace...),
		Status:     input.Status,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}
}
