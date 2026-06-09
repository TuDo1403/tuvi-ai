package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadUsesDefaultsWithoutConfigFile(t *testing.T) {
	chdir(t, t.TempDir())
	clearRuntimeEnv(t)

	settings, err := Load()

	require.NoError(t, err)
	require.Empty(t, settings.Runtime.DatabaseURL)
	require.Equal(t, DefaultMigrationsDir, settings.Runtime.MigrationsDir)
	require.Equal(t, DefaultKnowledgeRoot, settings.Runtime.KnowledgeRoot)
	require.True(t, settings.Runtime.AutoMigrate)
	require.True(t, settings.Runtime.KnowledgeIndexOnStart)
	require.Equal(t, ":"+DefaultHTTPPort, settings.HTTP.Addr)
	require.Equal(t, DefaultWebDir, settings.HTTP.WebDir)
	require.Equal(t, DefaultLogLevel, settings.Logger.Level)
}

func TestLoadHonorsEnvironmentOverrides(t *testing.T) {
	chdir(t, t.TempDir())
	clearRuntimeEnv(t)
	t.Setenv("DATABASE_URL", "postgres://tuvi:tuvi@localhost:5434/tuvi?sslmode=disable")
	t.Setenv("PORT", "9090")
	t.Setenv("TUVI_WEB_DIR", "/srv/web")
	t.Setenv("TUVI_AUTO_MIGRATE", "false")
	t.Setenv("TUVI_KNOWLEDGE_INDEX_ON_START", "0")
	t.Setenv("TUVI_MIGRATIONS_DIR", "custom/migrations")
	t.Setenv("TUVI_KNOWLEDGE_ROOT", "/srv/knowledge")
	t.Setenv("TUVI_LOG_LEVEL", "debug")
	t.Setenv("TUVI_LOG_FORMAT", "json")

	settings, err := Load()

	require.NoError(t, err)
	require.Equal(t, "postgres://tuvi:tuvi@localhost:5434/tuvi?sslmode=disable", settings.Runtime.DatabaseURL)
	require.Equal(t, ":9090", settings.HTTP.Addr)
	require.Equal(t, "/srv/web", settings.HTTP.WebDir)
	require.False(t, settings.Runtime.AutoMigrate)
	require.False(t, settings.Runtime.KnowledgeIndexOnStart)
	require.Equal(t, "custom/migrations", settings.Runtime.MigrationsDir)
	require.Equal(t, "/srv/knowledge", settings.Runtime.KnowledgeRoot)
	require.Equal(t, "debug", settings.Logger.Level)
	require.Equal(t, "json", settings.Logger.Format)
}

func TestLoadReadsLegacyConfigYAML(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)
	clearRuntimeEnv(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(`
server:
  port: "8181"
logging:
  log_level: "warn"
  log_format: "terminal"
`), 0o600))

	settings, err := Load()

	require.NoError(t, err)
	require.Equal(t, ":8181", settings.HTTP.Addr)
	require.Equal(t, "warn", settings.Logger.Level)
	require.Equal(t, "terminal", settings.Logger.Format)
}

func TestDiscoverKnowledgeRootWalksUpFromNestedBackendDir(t *testing.T) {
	dir := t.TempDir()
	knowledgeRoot := filepath.Join(dir, "data", "preprocessed", "1")
	nestedBackendDir := filepath.Join(dir, "api", "internal", "app")
	require.NoError(t, os.MkdirAll(knowledgeRoot, 0o755))
	require.NoError(t, os.MkdirAll(nestedBackendDir, 0o755))
	chdir(t, nestedBackendDir)
	knowledgeRoot, err := filepath.EvalSymlinks(knowledgeRoot)
	require.NoError(t, err)

	require.Equal(t, knowledgeRoot, DiscoverKnowledgeRoot())
}

func TestDiscoverWebDirWalksUpFromNestedBackendDir(t *testing.T) {
	dir := t.TempDir()
	webDir := filepath.Join(dir, "web")
	nestedBackendDir := filepath.Join(dir, "api", "cmd", "server")
	require.NoError(t, os.MkdirAll(webDir, 0o755))
	require.NoError(t, os.MkdirAll(nestedBackendDir, 0o755))
	chdir(t, nestedBackendDir)
	webDir, err := filepath.EvalSymlinks(webDir)
	require.NoError(t, err)

	require.Equal(t, webDir, DiscoverWebDir())
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	original, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(original))
	})
}

func clearRuntimeEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"DATABASE_URL",
		"PORT",
		"TUVI_HTTP_ADDR",
		"TUVI_WEB_DIR",
		"TUVI_AUTO_MIGRATE",
		"TUVI_KNOWLEDGE_INDEX_ON_START",
		"TUVI_MIGRATIONS_DIR",
		"TUVI_KNOWLEDGE_ROOT",
		"TUVI_LOG_LEVEL",
		"TUVI_LOG_FORMAT",
		"TUVI_LOG_DEVELOPMENT",
	} {
		t.Setenv(name, "")
	}
}
