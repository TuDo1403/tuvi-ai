package knowledge

import "strings"

func Snippet(content string) string {
	content = strings.Join(strings.Fields(content), " ")
	runes := []rune(content)
	if len(runes) <= 320 {
		return content
	}
	return string(runes[:320]) + "..."
}

func chunkText(doc Document, chunk Chunk) string {
	parts := []string{doc.Title, chunk.Heading, chunk.Content}
	return strings.Join(parts, "\n")
}
