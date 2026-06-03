package frontend

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStaticFrontendCallsChartAPI(t *testing.T) {
	root := filepath.Clean("../../../web")
	index, err := os.ReadFile(filepath.Join(root, "index.html"))
	require.NoError(t, err)
	require.Contains(t, string(index), "app.js")
	require.Contains(t, string(index), "TuVi")

	app, err := os.ReadFile(filepath.Join(root, "app.js"))
	require.NoError(t, err)
	text := string(app)
	require.Contains(t, text, "/v1/charts")
	require.Contains(t, text, "fetch(")
	require.Contains(t, text, "renderBoard")
}
