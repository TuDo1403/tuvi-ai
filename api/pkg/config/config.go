package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	mapstructure "github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

const (
	DefaultMigrationsDir = "db/migrations"
	DefaultKnowledgeRoot = "data/preprocessed/1"
	DefaultHTTPPort      = "8081"
	DefaultWebDir        = "web"
	DefaultLogLevel      = "info"
	DefaultLogFormat     = "console"
)

type Runtime struct {
	DatabaseURL           string `mapstructure:"database_url"`
	MigrationsDir         string `mapstructure:"migrations_dir"`
	KnowledgeRoot         string `mapstructure:"knowledge_root"`
	AutoMigrate           bool   `mapstructure:"auto_migrate"`
	KnowledgeIndexOnStart bool   `mapstructure:"knowledge_index_on_start"`
}

type HTTP struct {
	Addr   string `mapstructure:"addr"`
	WebDir string `mapstructure:"web_dir"`
}

type Logger struct {
	Level       string `mapstructure:"level"`
	Format      string `mapstructure:"format"`
	Development bool   `mapstructure:"development"`
}

type Settings struct {
	Runtime Runtime `mapstructure:"runtime"`
	HTTP    HTTP    `mapstructure:"http"`
	Logger  Logger  `mapstructure:"logger"`
}

func Load() (Settings, error) {
	v := newViper()
	if err := readConfig(v); err != nil {
		return Settings{}, err
	}
	return decode(v)
}

func DiscoverKnowledgeRoot() string {
	if root, ok := discoverExistingDir("data", "preprocessed", "1"); ok {
		return root
	}
	if root, ok := discoverExistingDir("data", "preprocessed"); ok {
		return root
	}
	return DefaultKnowledgeRoot
}

func DiscoverWebDir() string {
	if root, ok := discoverExistingDir("web"); ok {
		return root
	}
	return DefaultWebDir
}

func discoverExistingDir(parts ...string) (string, bool) {
	for _, base := range discoveryBases() {
		candidate := filepath.Join(append([]string{base}, parts...)...)
		info, err := os.Stat(candidate)
		if err == nil && info.IsDir() {
			return candidate, true
		}
	}
	return "", false
}

func discoveryBases() []string {
	bases := make([]string, 0, 8)
	addAncestors := func(start string) {
		if start == "" {
			return
		}
		dir, err := filepath.Abs(start)
		if err != nil {
			return
		}
		for {
			bases = append(bases, dir)
			parent := filepath.Dir(dir)
			if parent == dir {
				return
			}
			dir = parent
		}
	}

	if cwd, err := os.Getwd(); err == nil {
		addAncestors(cwd)
	}
	if exe, err := os.Executable(); err == nil {
		addAncestors(filepath.Dir(exe))
	}
	return bases
}

func newViper() *viper.Viper {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("..")
	v.AddConfigPath("../..")
	v.AddConfigPath("../../..")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("runtime.migrations_dir", DefaultMigrationsDir)
	v.SetDefault("runtime.auto_migrate", true)
	v.SetDefault("runtime.knowledge_index_on_start", true)
	v.SetDefault("http.web_dir", DiscoverWebDir())
	v.SetDefault("logger.development", false)

	bindEnv(v, "runtime.database_url", "DATABASE_URL")
	bindEnv(v, "runtime.migrations_dir", "TUVI_MIGRATIONS_DIR")
	bindEnv(v, "runtime.knowledge_root", "TUVI_KNOWLEDGE_ROOT")
	bindEnv(v, "runtime.auto_migrate", "TUVI_AUTO_MIGRATE")
	bindEnv(v, "runtime.knowledge_index_on_start", "TUVI_KNOWLEDGE_INDEX_ON_START")
	bindEnv(v, "http.addr", "TUVI_HTTP_ADDR")
	bindEnv(v, "http.port", "PORT")
	bindEnv(v, "http.web_dir", "TUVI_WEB_DIR")
	bindEnv(v, "logger.level", "TUVI_LOG_LEVEL")
	bindEnv(v, "logger.format", "TUVI_LOG_FORMAT")
	bindEnv(v, "logger.development", "TUVI_LOG_DEVELOPMENT")

	return v
}

func readConfig(v *viper.Viper) error {
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) {
			return nil
		}
		return fmt.Errorf("read config: %w", err)
	}
	return nil
}

func decode(v *viper.Viper) (Settings, error) {
	raw := map[string]any{
		"runtime": map[string]any{
			"database_url":             strings.TrimSpace(v.GetString("runtime.database_url")),
			"migrations_dir":           firstNonBlank(v.GetString("runtime.migrations_dir"), DefaultMigrationsDir),
			"knowledge_root":           firstNonBlank(v.GetString("runtime.knowledge_root"), DiscoverKnowledgeRoot()),
			"auto_migrate":             v.GetBool("runtime.auto_migrate"),
			"knowledge_index_on_start": v.GetBool("runtime.knowledge_index_on_start"),
		},
		"http": map[string]any{
			"addr":    httpAddr(v),
			"web_dir": firstNonBlank(v.GetString("http.web_dir"), DefaultWebDir),
		},
		"logger": map[string]any{
			"level":       firstNonBlank(v.GetString("logger.level"), v.GetString("logging.log_level"), DefaultLogLevel),
			"format":      firstNonBlank(v.GetString("logger.format"), v.GetString("logging.log_format"), DefaultLogFormat),
			"development": v.GetBool("logger.development"),
		},
	}

	var settings Settings
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:           &settings,
		TagName:          "mapstructure",
		WeaklyTypedInput: true,
	})
	if err != nil {
		return Settings{}, fmt.Errorf("create config decoder: %w", err)
	}
	if err := decoder.Decode(raw); err != nil {
		return Settings{}, fmt.Errorf("decode config: %w", err)
	}
	return settings, nil
}

func httpAddr(v *viper.Viper) string {
	if addr := strings.TrimSpace(v.GetString("http.addr")); addr != "" {
		return addr
	}
	port := firstNonBlank(v.GetString("http.port"), v.GetString("server.port"), DefaultHTTPPort)
	if strings.HasPrefix(port, ":") {
		return port
	}
	return ":" + port
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func bindEnv(v *viper.Viper, key string, envVars ...string) {
	args := append([]string{key}, envVars...)
	if err := v.BindEnv(args...); err != nil {
		panic(fmt.Sprintf("bind config env %s: %v", key, err))
	}
}
