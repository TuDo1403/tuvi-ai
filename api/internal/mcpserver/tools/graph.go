package tools

import (
	"context"
	"fmt"
	"strings"
	"tuvi/internal/board"
)

func (s *Server) callNodeGet(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	nodeID := strings.TrimSpace(parsed.NodeID)
	if nodeID == "" {
		return errorResult(fmt.Errorf("node_id is required")), nil
	}
	id, graph, err := s.buildGraph(args)
	if err != nil {
		return errorResult(err), nil
	}
	for _, node := range graph.Nodes {
		if node.ID != nodeID {
			continue
		}
		edges := make([]board.GraphEdgeDTO, 0)
		for _, edge := range graph.Edges {
			if edge.From == nodeID || edge.To == nodeID {
				edges = append(edges, edge)
			}
		}
		return jsonResult(NodePayload{ID: id, Node: node, Edges: edges})
	}
	return errorResult(fmt.Errorf("node %q not found", nodeID)), nil
}

func (s *Server) callEntitySearch(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	queryText := rawQueryString(parsed.Query)
	query := normalizeSearch(queryText)
	if query == "" {
		return errorResult(fmt.Errorf("query is required")), nil
	}
	_, graph, err := s.buildGraph(args)
	if err != nil {
		return errorResult(err), nil
	}
	limit := parsed.Limit
	if limit <= 0 {
		limit = 10
	}
	results := []EntitySearchResult{}
	for _, node := range graph.Nodes {
		haystack := normalizeSearch(strings.Join([]string{
			node.ID,
			node.Kind,
			node.Label,
			node.Branch,
			node.Role,
			node.Star,
			node.Pattern,
			node.PatternNarrative,
		}, " "))
		if !strings.Contains(haystack, query) {
			continue
		}
		results = append(results, EntitySearchResult{NodeID: node.ID, Kind: node.Kind, Label: node.Label, Reason: "label"})
		if len(results) >= limit {
			break
		}
	}
	return jsonResult(EntitySearchPayload{Query: queryText, Results: results})
}

func (s *Server) callPlacementExplain(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	nodeID := strings.TrimSpace(parsed.NodeID)
	if nodeID == "" {
		return errorResult(fmt.Errorf("node_id is required")), nil
	}
	_, graph, err := s.buildGraph(args)
	if err != nil {
		return errorResult(err), nil
	}
	for _, node := range graph.Nodes {
		if node.ID != nodeID {
			continue
		}
		if node.Kind != "placement" {
			return errorResult(fmt.Errorf("node %q is not a placement", nodeID)), nil
		}
		parts := []string{node.Star}
		if node.Branch != "" {
			parts = append(parts, "an tại cung "+node.Branch)
		}
		if node.Layer != "" {
			parts = append(parts, "thuộc lớp "+node.Layer)
		}
		if node.Transform != "" {
			parts = append(parts, "mang "+node.Transform)
		}
		return jsonResult(PlacementExplainPayload{ID: nodeID, Node: node, Text: strings.Join(parts, ", ") + "."})
	}
	return errorResult(fmt.Errorf("node %q not found", nodeID)), nil
}

func (s *Server) callKnowledgeSearch(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	queryText := rawQueryString(parsed.Query)
	if strings.TrimSpace(queryText) == "" {
		return errorResult(fmt.Errorf("query is required")), nil
	}
	limit := parsed.Limit
	if limit <= 0 {
		limit = 5
	}
	if s.knowledgeSearcher == nil {
		return jsonResult(KnowledgeSearchPayload{Query: queryText})
	}
	results, err := s.knowledgeSearcher.Search(context.Background(), queryText, limit)
	if err != nil {
		return errorResult(err), nil
	}
	out := make([]KnowledgeResult, 0, len(results))
	for _, result := range results {
		out = append(out, KnowledgeResult{
			Source:   result.Source,
			Title:    result.Title,
			Snippet:  result.Snippet,
			Score:    result.Score,
			Metadata: result.Metadata,
		})
	}
	return jsonResult(KnowledgeSearchPayload{Query: queryText, Results: out})
}
