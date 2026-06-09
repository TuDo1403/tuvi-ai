package ansao

import (
	"testing"

	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
)

func BenchmarkBuildNatalChart(b *testing.B) {
	conv := convention.CohocVNReference()
	subject := SubjectFromSolar(15, 8, 1990, 12, 0, true)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		nc, err := Build(subject, conv)
		if err != nil {
			b.Fatal(err)
		}
		if len(nc.Placements) == 0 {
			b.Fatal("expected placements")
		}
	}
}

func BenchmarkBuildNatalChartVariedSubjects(b *testing.B) {
	conv := convention.CohocVNReference()
	subjects := []chart.Subject{
		SubjectFromSolar(15, 8, 1990, 12, 0, true),
		SubjectFromSolar(22, 5, 1985, 3, 0, false),
		SubjectFromSolar(3, 12, 2004, 2, 30, false),
		SubjectFromLunar(6, 12, 1990, false, 10, true),
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		nc, err := Build(subjects[i%len(subjects)], conv)
		if err != nil {
			b.Fatal(err)
		}
		if len(nc.Placements) == 0 {
			b.Fatal("expected placements")
		}
	}
}
