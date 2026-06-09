package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"tuvi/internal/core/project"
)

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
