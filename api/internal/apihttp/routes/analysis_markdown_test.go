package routes

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserFacingAnalysisMarkdownDropsPreHeadingProgress(t *testing.T) {
	raw := "Tôi sẽ dựng bài theo trục nguyên cục trước.Tôi có đủ dữ kiện.## 1. Nhận định thẳng\n\nNội dung chính."

	markdown := userFacingAnalysisMarkdown(raw)

	require.Equal(t, "## 1. Nhận định thẳng\n\nNội dung chính.", markdown)
}
