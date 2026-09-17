package vocab

import (
	"strings"
	"tuvi/internal/core/textnorm"
)

type Term[T comparable] struct {
	Value   T
	ID      string
	Labels  map[string]string
	Aliases []string
}

type Registry[T comparable] struct {
	terms   []Term[T]
	byValue map[T]Term[T]
	byExact map[string]T
	byAlias map[string]T
}

func NewRegistry[T comparable](terms []Term[T]) Registry[T] {
	copied := make([]Term[T], len(terms))
	copy(copied, terms)
	r := Registry[T]{
		terms:   copied,
		byValue: make(map[T]Term[T], len(copied)),
		byExact: make(map[string]T, len(copied)),
		byAlias: make(map[string]T, len(copied)),
	}
	for _, term := range copied {
		r.byValue[term.Value] = term
		r.addAlias(term.ID, term.Value)
		for _, label := range term.Labels {
			r.addAlias(label, term.Value)
		}
		for _, alias := range term.Aliases {
			r.addAlias(alias, term.Value)
		}
	}
	return r
}

func (r Registry[T]) ID(value T) string {
	term, ok := r.byValue[value]
	if !ok {
		return ""
	}
	return term.ID
}

func (r Registry[T]) Enum() []string {
	out := make([]string, 0, len(r.terms))
	for _, term := range r.terms {
		out = append(out, term.ID)
	}
	return out
}

func (r Registry[T]) Parse(value string) (T, bool) {
	if parsed, ok := r.byExact[strings.ToLower(strings.TrimSpace(value))]; ok {
		return parsed, true
	}
	parsed, ok := r.byAlias[textnorm.NormalizeSearch(value)]
	return parsed, ok
}

func (r Registry[T]) Label(value T, locale string) string {
	term, ok := r.byValue[value]
	if !ok {
		return ""
	}
	if label := term.Labels[locale]; label != "" {
		return label
	}
	return term.ID
}

func (r Registry[T]) Aliases(value T) []string {
	term, ok := r.byValue[value]
	if !ok {
		return nil
	}
	out := make([]string, 0, len(term.Aliases)+len(term.Labels)+1)
	out = append(out, term.ID)
	for _, label := range term.Labels {
		out = append(out, label)
	}
	out = append(out, term.Aliases...)
	return out
}

func (r Registry[T]) addAlias(alias string, value T) {
	exactKey := strings.ToLower(strings.TrimSpace(alias))
	if exactKey != "" {
		r.byExact[exactKey] = value
	}
	key := textnorm.NormalizeSearch(alias)
	if key == "" {
		return
	}
	if _, exists := r.byAlias[key]; exists {
		return
	}
	r.byAlias[key] = value
}
