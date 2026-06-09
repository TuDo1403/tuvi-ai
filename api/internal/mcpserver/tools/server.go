package tools

import (
	"context"
	"fmt"
	"time"
	"tuvi/internal/board"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/knowledge"
	"tuvi/internal/store"
	"tuvi/internal/telemetry"
)

// Server owns MCP tool dependencies and dispatches individual tool calls.
type Server struct {
	conv                  convention.Convention
	chartRepo             store.ChartRepository
	analysisRepo          store.AnalysisRepository
	patternKnowledgeRepo  store.PatternKnowledgeRepository
	analysisWritesEnabled bool
	knowledgeRoot         string
	knowledgeSearcher     knowledge.Searcher
	cache                 *store.NatalCache
}

// Options configures optional MCP tool integrations.
type Options struct {
	ChartRepository            store.ChartRepository
	AnalysisRepository         store.AnalysisRepository
	PatternKnowledgeRepository store.PatternKnowledgeRepository
	AnalysisWritesEnabled      bool
	KnowledgeRoot              string
	KnowledgeSearcher          knowledge.Searcher
	Cache                      *store.NatalCache
}

func NewServer(conv convention.Convention, opts Options) *Server {
	analysisRepo := opts.AnalysisRepository
	if analysisRepo == nil {
		analysisRepo = store.NewMemoryAnalysisRepository()
	}
	patternKnowledgeRepo := opts.PatternKnowledgeRepository
	if patternKnowledgeRepo == nil {
		patternKnowledgeRepo = store.NewMemoryPatternKnowledgeRepository()
	}
	cache := opts.Cache
	if cache == nil {
		cache = store.NewNatalCache(64)
	}
	return &Server{
		conv:                  conv,
		chartRepo:             opts.ChartRepository,
		analysisRepo:          analysisRepo,
		patternKnowledgeRepo:  patternKnowledgeRepo,
		analysisWritesEnabled: opts.AnalysisWritesEnabled,
		knowledgeRoot:         opts.KnowledgeRoot,
		knowledgeSearcher:     opts.KnowledgeSearcher,
		cache:                 cache,
	}
}

func (s *Server) CallTool(ctx context.Context, name string, args map[string]any) (result CallResult, err error) {
	started := time.Now()
	defer func() {
		status := "ok"
		if err != nil || result.IsError {
			status = "error"
		}
		telemetry.ObserveMCPTool(name, status, telemetry.Since(started))
	}()
	select {
	case <-ctx.Done():
		return CallResult{}, ctx.Err()
	default:
	}

	switch name {
	case "chart.get":
		_, dto, err := s.buildBoard(args)
		if err != nil {
			return errorResult(err), nil
		}
		return jsonResult(ChartPayload{ID: dto.Center.BuildHash, Board: dto})
	case "palace.get":
		nc, dto, parsed, err := s.buildBoardWithArgs(args)
		if err != nil {
			return errorResult(err), nil
		}
		if t, err := timeCoordFromArgs(parsed, false); err != nil {
			return errorResult(err), nil
		} else if t.Year > 0 {
			dto, err = board.BuildView(nc, t, s.conv)
			if err != nil {
				return errorResult(err), nil
			}
		}
		branch, err := branchFromArgs(nc, parsed)
		if err != nil {
			return errorResult(err), nil
		}
		cell := dto.Cells[branch]
		return jsonResult(PalacePayload{
			ID:       dto.Center.BuildHash,
			RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
			Role:     cell.Role,
			BranchID: branchID(branch),
			Branch:   cell.Branch,
			Cell:     cell,
		})
	case "viewing_set.get":
		nc, dto, parsed, err := s.buildBoardWithArgs(args)
		if err != nil {
			return errorResult(err), nil
		}
		if t, err := timeCoordFromArgs(parsed, false); err != nil {
			return errorResult(err), nil
		} else if t.Year > 0 {
			dto, err = board.BuildView(nc, t, s.conv)
			if err != nil {
				return errorResult(err), nil
			}
		}
		branch, err := branchFromArgs(nc, parsed)
		if err != nil {
			return errorResult(err), nil
		}
		set := chart.ViewingSet(branch)
		cells := make([]board.CellDTO, 0, len(set))
		branches := make([]string, 0, len(set))
		members := make([]ViewingMemberDTO, 0, len(set))
		relations := []string{"focus", "triad_forward", "triad_backward", "opposition"}
		lex := lexicon.Vietnamese
		for i, b := range set {
			cell := dto.Cells[b]
			branches = append(branches, lex.Branch(b))
			cells = append(cells, cell)
			members = append(members, ViewingMemberDTO{
				Relation: relations[i],
				RoleID:   roleID(canon.PalaceRole(cell.RoleID)),
				Role:     cell.Role,
				BranchID: branchID(b),
				Branch:   cell.Branch,
				Cell:     cell,
			})
		}
		focus := dto.Cells[branch]
		return jsonResult(ViewingSetPayload{
			ID:       dto.Center.BuildHash,
			RoleID:   roleID(canon.PalaceRole(focus.RoleID)),
			Role:     focus.Role,
			BranchID: branchID(branch),
			Branch:   focus.Branch,
			Members:  members,
			Branches: branches,
			Cells:    cells,
		})
	case "relations.get":
		nc, dto, parsed, err := s.buildBoardWithArgs(args)
		if err != nil {
			return errorResult(err), nil
		}
		branch, err := branchFromArgs(nc, parsed)
		if err != nil {
			return errorResult(err), nil
		}
		triad := chart.Triad(branch)
		left, right := chart.Flanking(branch)
		lex := lexicon.Vietnamese
		branchRef := func(b canon.Branch) BranchRefDTO {
			return BranchRefDTO{BranchID: branchID(b), Branch: lex.Branch(b)}
		}
		return jsonResult(RelationsPayload{
			ID:         dto.Center.BuildHash,
			BranchID:   branchID(branch),
			Branch:     lex.Branch(branch),
			Opposition: branchRef(chart.Opposition(branch)),
			Triad:      []BranchRefDTO{branchRef(triad[0]), branchRef(triad[1]), branchRef(triad[2])},
			Harmony:    branchRef(chart.Harmony(branch)),
			Flanking:   []BranchRefDTO{branchRef(left), branchRef(right)},
		})
	case "view.get":
		id, _, dto, err := s.buildProjectedBoard(args)
		if err != nil {
			return errorResult(err), nil
		}
		return jsonResult(ViewPayload{ID: id, Board: dto})
	case "graph.get":
		id, graph, err := s.buildGraph(args)
		if err != nil {
			return errorResult(err), nil
		}
		return jsonResult(GraphPayload{ID: id, Graph: graph})
	case "node.get":
		return s.callNodeGet(args)
	case "entity.search":
		return s.callEntitySearch(args)
	case "placement.explain":
		return s.callPlacementExplain(args)
	case "knowledge.search":
		return s.callKnowledgeSearch(args)
	case "knowledge.card.get":
		return s.callKnowledgeCardGet(ctx, args)
	case "knowledge.card.batch_get":
		return s.callKnowledgeCardBatchGet(ctx, args)
	case "knowledge.card.update":
		return s.callKnowledgeCardUpdate(ctx, args)
	case "calendar.resolve":
		return s.callCalendarResolve(args)
	case "overview.get":
		return s.callOverviewGet(args)
	case "palace_context.get":
		return s.callPalaceContextGet(args)
	case "time_layers.get":
		return s.callTimeLayersGet(args)
	case "timeline.search":
		return s.callTimelineSearch(args)
	case "transforms.get":
		return s.callTransformsGet(args)
	case "reading_context.get":
		return s.callReadingContextGet(ctx, args)
	case "analysis.validate":
		return s.callAnalysisValidate(args)
	case "pattern.match":
		return s.callPatternMatch(args)
	case "analysis.get":
		return s.callAnalysisGet(ctx, args)
	case "analysis.update":
		return s.callAnalysisUpdate(ctx, args)
	default:
		return CallResult{}, fmt.Errorf("unknown tool %q", name)
	}
}
