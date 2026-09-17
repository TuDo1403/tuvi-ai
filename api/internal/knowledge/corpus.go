package knowledge

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const maxChunkRunes = 1800

// LoadDirectory reads Markdown and text knowledge files under root.
func LoadDirectory(root string) ([]Document, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, fmt.Errorf("knowledge: root is required")
	}
	info, err := os.Stat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("knowledge: stat root: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("knowledge: root is not a directory: %s", root)
	}
	var docs []Document
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() || !knowledgeFile(d.Name()) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = d.Name()
		}
		source := filepath.ToSlash(rel)
		content := strings.TrimSpace(string(data))
		if content == "" {
			return nil
		}
		docs = append(docs, Document{
			SourcePath: source,
			SourceHash: shaHex(content),
			Title:      documentTitle(source, content),
			Kind:       documentKind(source),
			Metadata: map[string]any{
				"folder": "1",
				"tags":   tagsFromSource(source),
			},
			Content: content,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].SourcePath < docs[j].SourcePath })
	return docs, nil
}

func ChunksForDocument(doc Document) []Chunk {
	sections := splitSections(doc.Content)
	out := make([]Chunk, 0, len(sections))
	for _, section := range sections {
		parts := splitLongSection(section.body, maxChunkRunes)
		for _, part := range parts {
			content := strings.TrimSpace(part)
			if content == "" {
				continue
			}
			idx := len(out)
			out = append(out, Chunk{
				SourcePath:  doc.SourcePath,
				ChunkIndex:  idx,
				Heading:     section.heading,
				Content:     content,
				TokenCount:  len(normalizedTokens(content)),
				Metadata:    doc.Metadata,
				ContentHash: shaHex(content),
			})
		}
	}
	return out
}

type section struct {
	heading string
	body    string
}

func splitSections(content string) []section {
	lines := strings.Split(content, "\n")
	var out []section
	current := section{}
	var b strings.Builder
	flush := func() {
		body := strings.TrimSpace(b.String())
		if body != "" {
			current.body = body
			out = append(out, current)
		}
		b.Reset()
	}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			flush()
			current = section{heading: strings.TrimSpace(strings.TrimLeft(trimmed, "#"))}
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	flush()
	if len(out) == 0 && strings.TrimSpace(content) != "" {
		return []section{{body: strings.TrimSpace(content)}}
	}
	return out
}

func splitLongSection(content string, maxRunes int) []string {
	runes := []rune(content)
	if len(runes) <= maxRunes {
		return []string{content}
	}
	var out []string
	start := 0
	for start < len(runes) {
		end := start + maxRunes
		if end > len(runes) {
			end = len(runes)
		}
		if end < len(runes) {
			for split := end; split > start+maxRunes/2; split-- {
				if runes[split-1] == '\n' || runes[split-1] == '.' {
					end = split
					break
				}
			}
		}
		out = append(out, string(runes[start:end]))
		start = end
	}
	return out
}

func knowledgeFile(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".txt")
}

func documentTitle(source, content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			title := strings.TrimSpace(strings.TrimLeft(line, "#"))
			if title != "" {
				return title
			}
		}
	}
	base := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	base = strings.TrimSuffix(base, ".knowledge")
	return strings.ReplaceAll(base, "-", " ")
}

func documentKind(source string) string {
	if strings.Contains(source, ".knowledge.") {
		return "knowledge"
	}
	return "markdown"
}

func tagsFromSource(source string) []string {
	base := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	base = strings.TrimSuffix(base, ".knowledge")
	parts := strings.FieldsFunc(base, func(r rune) bool { return r == '-' || r == '_' })
	tags := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			tags = append(tags, part)
		}
	}
	return tags
}

func shaHex(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}
