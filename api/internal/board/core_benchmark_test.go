package board

import (
	"testing"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
)

func BenchmarkBuildBoardDTO(b *testing.B) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(15, 8, 1990, 12, 0, true), conv)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dto, err := Build(nc, conv)
		if err != nil {
			b.Fatal(err)
		}
		if len(dto.Cells) != 12 {
			b.Fatalf("expected 12 cells, got %d", len(dto.Cells))
		}
	}
}

func BenchmarkProjectAndBuildViewDTO(b *testing.B) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	if err != nil {
		b.Fatal(err)
	}
	time := project.TimeCoord{Year: 2026, Month: 4, Day: 10}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dto, err := BuildView(nc, time, conv)
		if err != nil {
			b.Fatal(err)
		}
		if len(dto.Cells) != 12 {
			b.Fatalf("expected 12 cells, got %d", len(dto.Cells))
		}
	}
}

func BenchmarkProjectOnly(b *testing.B) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	if err != nil {
		b.Fatal(err)
	}
	time := project.TimeCoord{Year: 2026, Month: 4, Day: 10}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		view, err := project.Project(nc, time, conv)
		if err != nil {
			b.Fatal(err)
		}
		if len(view.Effective) == 0 {
			b.Fatal("expected effective placements")
		}
	}
}

func BenchmarkBuildGraphDTO(b *testing.B) {
	conv := convention.CohocVNReference()
	nc, err := ansao.Build(ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false), conv)
	if err != nil {
		b.Fatal(err)
	}
	view, err := project.Project(nc, project.TimeCoord{Year: 2026, Month: 4}, conv)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		graph := BuildGraph(view, conv)
		if len(graph.Nodes) == 0 || len(graph.Edges) == 0 {
			b.Fatal("expected graph nodes and edges")
		}
	}
}
