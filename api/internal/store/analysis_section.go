package store

import (
	"encoding/json"
	"time"
)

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
