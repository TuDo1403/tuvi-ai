package tools

import "tuvi/internal/core/vocab"

type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func (s *Server) Tools() []Tool {
	roleEnum := vocab.Roles.Enum()
	branchEnum := vocab.Branches.Enum()
	birthSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"calendar":         map[string]any{"type": "string", "enum": vocab.Calendars.Enum()},
			"day":              map[string]any{"type": "integer"},
			"month":            map[string]any{"type": "integer"},
			"year":             map[string]any{"type": "integer"},
			"hour":             map[string]any{"type": "integer"},
			"minute":           map[string]any{"type": "integer"},
			"male":             map[string]any{"type": "boolean"},
			"leap_month":       map[string]any{"type": "boolean"},
			"birth_date_solar": map[string]any{"type": "boolean"},
			"chart_id":         map[string]any{"type": "string"},
		},
	}
	roleSchema := cloneSchema(birthSchema)
	roleProps := roleSchema["properties"].(map[string]any)
	roleProps["role"] = map[string]any{"type": "string", "enum": roleEnum}
	roleProps["branch"] = map[string]any{"type": "string", "enum": branchEnum}
	roleProps["include_phi_hoa"] = map[string]any{"type": "boolean"}
	timeSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"mode":       map[string]any{"type": "string", "enum": vocab.TimeModes.Enum()},
			"calendar":   map[string]any{"type": "string", "enum": vocab.CalendarInputModes.Enum()},
			"timezone":   map[string]any{"type": "string", "description": "IANA timezone name for local current/relative time, for example Asia/Ho_Chi_Minh for Vietnam. Do not substitute UTC unless the user explicitly asks for UTC."},
			"relative":   map[string]any{"type": "string"},
			"year":       map[string]any{"type": "integer"},
			"month":      map[string]any{"type": "integer"},
			"day":        map[string]any{"type": "integer"},
			"hour":       map[string]any{"type": "integer"},
			"minute":     map[string]any{"type": "integer"},
			"leap_month": map[string]any{"type": "boolean"},
		},
	}
	calendarResolveSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"mode":       map[string]any{"type": "string", "enum": vocab.TimeModes.Enum()},
			"calendar":   map[string]any{"type": "string", "enum": vocab.CalendarInputModes.Enum()},
			"timezone":   map[string]any{"type": "string", "description": "IANA timezone name for local current/relative time, for example Asia/Ho_Chi_Minh for Vietnam. Do not substitute UTC unless the user explicitly asks for UTC."},
			"relative":   map[string]any{"type": "string"},
			"year":       map[string]any{"type": "integer"},
			"month":      map[string]any{"type": "integer"},
			"day":        map[string]any{"type": "integer"},
			"hour":       map[string]any{"type": "integer"},
			"minute":     map[string]any{"type": "integer"},
			"leap_month": map[string]any{"type": "boolean"},
		},
	}
	roleProps["time"] = timeSchema
	graphSchema := cloneSchema(birthSchema)
	graphSchema["properties"].(map[string]any)["time"] = timeSchema
	transformSchema := cloneSchema(roleSchema)
	transformSchema["properties"].(map[string]any)["source"] = map[string]any{"type": "string", "enum": vocab.TransformSources.Enum()}
	timelineRangeSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"mode":        map[string]any{"type": "string", "enum": vocab.TimelineModes.Enum()},
			"from_age":    map[string]any{"type": "integer"},
			"to_age":      map[string]any{"type": "integer"},
			"from_year":   map[string]any{"type": "integer"},
			"to_year":     map[string]any{"type": "integer"},
			"from_month":  map[string]any{"type": "integer"},
			"to_month":    map[string]any{"type": "integer"},
			"from_day":    map[string]any{"type": "integer"},
			"to_day":      map[string]any{"type": "integer"},
			"from_hour":   map[string]any{"type": "integer"},
			"to_hour":     map[string]any{"type": "integer"},
			"anchor_year": map[string]any{"type": "integer"},
			"direction":   map[string]any{"type": "string", "enum": vocab.TimelineDirections.Enum()},
			"years":       map[string]any{"type": "integer"},
		},
	}
	timelineSelectorSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"scope": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"role":   map[string]any{"type": "string", "enum": roleEnum},
					"branch": map[string]any{"type": "string", "enum": branchEnum},
				},
			},
			"relations": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"role":      map[string]any{"type": "string", "enum": roleEnum},
			"branch":    map[string]any{"type": "string", "enum": branchEnum},
		},
	}
	timelineCriterionSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"id":           map[string]any{"type": "string"},
			"kind":         map[string]any{"type": "string"},
			"layer":        map[string]any{"type": "string"},
			"source_layer": map[string]any{"type": "string"},
			"transform_id": map[string]any{"type": "string"},
			"star_id":      map[string]any{"type": "string"},
			"stars":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"class":        map[string]any{"type": "string"},
			"min_count":    map[string]any{"type": "integer"},
			"cycle":        map[string]any{"type": "string"},
			"mode":         map[string]any{"type": "string"},
			"where":        timelineSelectorSchema,
			"from":         timelineSelectorSchema,
			"to":           timelineSelectorSchema,
			"target":       timelineSelectorSchema,
			"by":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"min_strength": map[string]any{"type": "string"},
			"weight":       map[string]any{"type": "integer"},
		},
	}
	timelineQuerySchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"must":                 map[string]any{"type": "array", "items": timelineCriterionSchema},
			"should":               map[string]any{"type": "array", "items": timelineCriterionSchema},
			"must_not":             map[string]any{"type": "array", "items": timelineCriterionSchema},
			"minimum_should_match": map[string]any{"type": "integer"},
		},
	}
	timelineSearchSchema := cloneSchema(birthSchema)
	timelineProps := timelineSearchSchema["properties"].(map[string]any)
	timelineProps["range"] = timelineRangeSchema
	timelineProps["grain"] = map[string]any{"type": "string", "enum": vocab.TimelineGrains.Enum()}
	timelineProps["topic"] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"role":   map[string]any{"type": "string", "enum": roleEnum},
			"branch": map[string]any{"type": "string", "enum": branchEnum},
		},
	}
	timelineProps["query"] = timelineQuerySchema
	timelineProps["return"] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"limit":            map[string]any{"type": "integer"},
			"include_evidence": map[string]any{"type": "boolean"},
			"include_scores":   map[string]any{"type": "boolean"},
			"group_by":         map[string]any{"type": "string"},
		},
	}
	patternSchema := cloneSchema(roleSchema)
	patternSchema["properties"].(map[string]any)["scope"] = map[string]any{"type": "string", "enum": vocab.PatternScopes.Enum()}
	patternSchema["properties"].(map[string]any)["topic"] = map[string]any{"type": "string"}
	patternSchema["properties"].(map[string]any)["limit"] = map[string]any{"type": "integer"}
	readingSchema := cloneSchema(transformSchema)
	readingSchema["properties"].(map[string]any)["question"] = map[string]any{"type": "string"}
	readingSchema["properties"].(map[string]any)["topic"] = map[string]any{"type": "string", "enum": vocab.ReadingTopics.Enum()}
	readingSchema["properties"].(map[string]any)["mode"] = map[string]any{"type": "string", "enum": vocab.ReadingModes.Enum()}
	readingSchema["properties"].(map[string]any)["method_profile"] = map[string]any{"type": "string", "enum": vocab.MethodProfiles.Enum()}
	readingSchema["properties"].(map[string]any)["reuse_memory"] = map[string]any{"type": "boolean"}
	validateSchema := cloneSchema(graphSchema)
	validateSchema["properties"].(map[string]any)["draft"] = map[string]any{"type": "string"}
	validateSchema["properties"].(map[string]any)["method_profile"] = map[string]any{"type": "string", "enum": vocab.MethodProfiles.Enum()}
	validateSchema["properties"].(map[string]any)["required_checks"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	validateSchema["properties"].(map[string]any)["evidence_refs"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	nodeSchema := cloneSchema(graphSchema)
	nodeSchema["properties"].(map[string]any)["node_id"] = map[string]any{"type": "string"}
	searchSchema := cloneSchema(graphSchema)
	searchSchema["properties"].(map[string]any)["query"] = map[string]any{"type": "string"}
	knowledgeSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{"type": "string"},
			"limit": map[string]any{"type": "integer"},
		},
	}
	patternKnowledgeSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"pattern_id":               map[string]any{"type": "string"},
			"pattern_ids":              map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"locale":                   map[string]any{"type": "string"},
			"status":                   map[string]any{"type": "string", "enum": []string{"candidate", "validated", "rejected", "stale"}},
			"statuses":                 map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": []string{"candidate", "validated", "rejected", "stale"}}},
			"version":                  map[string]any{"type": "integer"},
			"aliases":                  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"summary":                  map[string]any{"type": "string"},
			"claims":                   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"applicability_rules":      map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"failure_modes":            map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"source_chunk_ids":         map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"created_from_run_id":      map[string]any{"type": "string"},
			"confidence":               map[string]any{"type": "string"},
			"pattern_contract_version": map[string]any{"type": "string"},
			"knowledge_corpus_hash":    map[string]any{"type": "string"},
			"prompt_version":           map[string]any{"type": "string"},
			"validated_at":             map[string]any{"type": "string"},
			"last_used_at":             map[string]any{"type": "string"},
			"metadata":                 map[string]any{"type": "object"},
			"limit":                    map[string]any{"type": "integer"},
		},
	}
	analysisSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"chart_id":    map[string]any{"type": "string"},
			"entity_addr": map[string]any{"type": "string"},
			"scope":       map[string]any{"type": "string"},
			"time":        timeSchema,
			"title":       map[string]any{"type": "string"},
			"markdown":    map[string]any{"type": "string"},
			"status":      map[string]any{"type": "string", "enum": vocab.AnalysisStatuses.Enum()},
			"locale":      map[string]any{"type": "string"},
			"model":       map[string]any{"type": "string"},
			"refs":        map[string]any{"type": "array"},
			"trace":       map[string]any{"type": "object"},
		},
	}

	tools := []Tool{
		{Name: "chart.get", Description: "Build a natal Tử Vi board from birth data.", InputSchema: birthSchema},
		{Name: "palace.get", Description: "Build a chart and return one palace by role or branch.", InputSchema: roleSchema},
		{Name: "viewing_set.get", Description: "Return tam phương tứ chính cells for a role or branch.", InputSchema: roleSchema},
		{Name: "relations.get", Description: "Return opposition, triad, harmony, and flanking branches.", InputSchema: roleSchema},
		{Name: "view.get", Description: "Return a projected board for a chart and time coordinate.", InputSchema: graphSchema},
		{Name: "graph.get", Description: "Return the localized chart graph for a natal or projected chart.", InputSchema: graphSchema},
		{Name: "node.get", Description: "Return one graph node and adjacent edges.", InputSchema: nodeSchema},
		{Name: "entity.search", Description: "Search graph entities by Vietnamese or ASCII labels.", InputSchema: searchSchema},
		{Name: "placement.explain", Description: "Return a concise explanation for a placement graph node.", InputSchema: nodeSchema},
		{Name: "knowledge.search", Description: "Search local deterministic Tu Vi knowledge snippets.", InputSchema: knowledgeSchema},
		{Name: "knowledge.card.get", Description: "Return reusable chart-agnostic doctrine cards for deterministic patterns.", InputSchema: patternKnowledgeSchema},
		{Name: "knowledge.card.batch_get", Description: "Return reusable chart-agnostic doctrine cards for multiple deterministic patterns.", InputSchema: patternKnowledgeSchema},
		{Name: "calendar.resolve", Description: "Resolve current, solar, lunar, or relative dates into deterministic lunar projection coordinates.", InputSchema: calendarResolveSchema},
		{Name: "overview.get", Description: "Return deterministic whole-chart structural anchors.", InputSchema: birthSchema},
		{Name: "palace_context.get", Description: "Return one palace with viewing-set, flank, harmony, marker, transform, and pattern context.", InputSchema: roleSchema},
		{Name: "time_layers.get", Description: "Return active Dai Van, Luu Nien, Tieu Han, Luu Nguyet, and Nhat Han stack for a projection time.", InputSchema: graphSchema},
		{Name: "timeline.search", Description: "Reverse-search major-cycle, yearly, monthly, daily, or hourly periods matching structured timing criteria.", InputSchema: timelineSearchSchema},
		{Name: "transforms.get", Description: "Return layered Tu Hoa transform lines and relation to a selected topic.", InputSchema: transformSchema},
		{Name: "reading_context.get", Description: "Return the deterministic context bundle needed for a disciplined reading.", InputSchema: readingSchema},
		{Name: "analysis.validate", Description: "Validate a draft reading against method and evidence requirements.", InputSchema: validateSchema},
		{Name: "pattern.match", Description: "Return deterministic cach cuc / pha cach pattern candidates.", InputSchema: patternSchema},
		{Name: "analysis.get", Description: "Return persisted entity-scoped analysis sections.", InputSchema: analysisSchema},
	}
	if s.analysisWritesEnabled {
		tools = append(tools, Tool{Name: "analysis.update", Description: "Persist one entity-scoped analysis section.", InputSchema: analysisSchema})
		tools = append(tools, Tool{Name: "knowledge.card.update", Description: "Persist one reusable chart-agnostic pattern doctrine card.", InputSchema: patternKnowledgeSchema})
	}
	return tools
}

func cloneSchema(src map[string]any) map[string]any {
	clone := map[string]any{}
	for k, v := range src {
		clone[k] = v
	}
	props := map[string]any{}
	for k, v := range src["properties"].(map[string]any) {
		props[k] = v
	}
	clone["properties"] = props
	return clone
}
