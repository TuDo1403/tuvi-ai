package knowledge

import (
	"context"
	"hash/fnv"
	"math"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// LocalEmbedder is a deterministic local embedder for offline semantic-ish search.
// It hashes normalized unigrams and bigrams into a fixed vector, then L2 normalizes.
type LocalEmbedder struct{}

func (LocalEmbedder) Model() string { return LocalEmbeddingModel }

func (LocalEmbedder) Embed(_ context.Context, inputs []string) ([][]float32, error) {
	out := make([][]float32, len(inputs))
	for i, input := range inputs {
		out[i] = embedText(input)
	}
	return out, nil
}

func embedText(input string) []float32 {
	vec := make([]float32, VectorDimensions)
	tokens := normalizedTokens(input)
	for i, token := range tokens {
		addFeature(vec, token, 1.0)
		if i > 0 {
			addFeature(vec, tokens[i-1]+"_"+token, 0.65)
		}
	}
	var normSq float64
	for _, v := range vec {
		normSq += float64(v * v)
	}
	if normSq == 0 {
		return vec
	}
	scale := float32(1 / math.Sqrt(normSq))
	for i := range vec {
		vec[i] *= scale
	}
	return vec
}

func addFeature(vec []float32, feature string, weight float32) {
	h := fnv.New32a()
	_, _ = h.Write([]byte(feature))
	idx := int(h.Sum32() % uint32(len(vec)))
	vec[idx] += weight
}

func normalizedTokens(input string) []string {
	input = removeDiacritics(strings.ToLower(input))
	fields := strings.FieldsFunc(input, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r))
	})
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if len([]rune(field)) < 2 {
			continue
		}
		out = append(out, field)
	}
	return out
}

func removeDiacritics(input string) string {
	decomposed := norm.NFD.String(input)
	var b strings.Builder
	b.Grow(len(input))
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		switch r {
		case 'đ':
			b.WriteRune('d')
		case 'Đ':
			b.WriteRune('D')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
