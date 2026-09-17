package pattern

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/project"
)

type candidateSet struct {
	focus    canon.Branch
	pool     []canon.Branch
	involved []canon.Branch
}

func candidateFor(focus canon.Branch, relation RelationMode) candidateSet {
	var pool []canon.Branch
	switch relation {
	case RelationTriad:
		triad := chart.Triad(focus)
		pool = append([]canon.Branch(nil), triad[:]...)
	case RelationOpposition:
		pool = []canon.Branch{focus, chart.Opposition(focus)}
	case RelationViewingSet:
		set := chart.ViewingSet(focus)
		pool = append([]canon.Branch(nil), set[:]...)
	default:
		pool = []canon.Branch{focus}
	}
	involved := append([]canon.Branch(nil), pool...)
	if !containsBranch(involved, focus) {
		involved = append(involved, focus)
	}
	sortBranches(involved)
	return candidateSet{focus: focus, pool: pool, involved: involved}
}

type placementRef struct {
	index      int
	star       canon.StarID
	branch     canon.Branch
	layer      canon.SourceLayer
	class      canon.StarKind
	brightness canon.Brightness
	transforms canon.TransformBits
}

type context struct {
	view  project.ChartView
	index map[canon.StarID][]placementRef
}

func newContext(view project.ChartView) context {
	out := context{view: view, index: map[canon.StarID][]placementRef{}}
	for i, p := range view.Effective {
		ref := placementRef{
			index:      i,
			star:       p.ID,
			branch:     p.At,
			layer:      p.Source.Layer,
			class:      p.Class,
			brightness: p.Brightness,
			transforms: p.Transforms,
		}
		out.index[p.ID] = append(out.index[p.ID], ref)
	}
	return out
}
