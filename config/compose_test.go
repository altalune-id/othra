package config

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type composeFile struct {
	Services map[string]struct {
		Image       string            `yaml:"image"`
		Environment map[string]string `yaml:"environment"`
		EnvFile     any               `yaml:"env_file"`
		Healthcheck struct {
			Test []string `yaml:"test"`
		} `yaml:"healthcheck"`
	} `yaml:"services"`
}

func readRepoFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", name))
	require.NoError(t, err)
	return string(b)
}

func readCompose(t *testing.T, name string) composeFile {
	t.Helper()
	var doc composeFile
	require.NoError(t, yaml.Unmarshal([]byte(readRepoFile(t, name)), &doc))
	require.Contains(t, doc.Services, "othra")
	return doc
}

func TestCompose_KeysAreConfigKeys(t *testing.T) {
	known := map[string]bool{
		// compose-only: the image tag, the published port and the dev stack's own passwords
		EnvPrefix + "_VERSION": true, EnvPrefix + "_PORT": true,
		EnvPrefix + "_DB_MIGRATOR_PASSWORD": true, EnvPrefix + "_DB_SERVICE_PASSWORD": true,
	}
	for _, k := range WalkEnvKeys(EnvPrefix) {
		known[k.Key] = true
	}
	keyRef := regexp.MustCompile(EnvPrefix + `_[A-Z0-9_]+`)
	for _, name := range []string{"compose.yaml", "compose.dev.yaml", "compose.env.example"} {
		for _, key := range keyRef.FindAllString(readRepoFile(t, name), -1) {
			assert.True(t, known[key], "%s names %s, which is not a config key", name, key)
		}
	}
}

func TestCompose_SuperuserPasswordStaysOutOfTheApp(t *testing.T) {
	for _, name := range []string{"compose.yaml", "compose.dev.yaml"} {
		app := readCompose(t, name).Services["othra"]
		if app.EnvFile != nil {
			value, ok := app.Environment["POSTGRES_PASSWORD"]
			assert.True(t, ok, "%s: env_file hands .env to the app, so POSTGRES_PASSWORD must be overridden", name)
			assert.Empty(t, value, name)
		}
		for key, value := range app.Environment {
			assert.NotContains(t, value, "${POSTGRES_PASSWORD", "%s: %s", name, key)
			assert.NotContains(t, value, "postgres://postgres:", "%s: %s", name, key)
		}
	}
}

func TestCompose_PostgresIsTheTestedVersion(t *testing.T) {
	image := readCompose(t, "compose.yaml").Services["postgres"].Image
	assert.Contains(t, readRepoFile(t, "internal/testutil/pgtest/pgtest.go"), `"`+image+`"`)
}

func TestCompose_AppHasAHealthcheck(t *testing.T) {
	app := readCompose(t, "compose.yaml").Services["othra"]
	assert.Equal(t, []string{"CMD", "/othra", "healthz"}, app.Healthcheck.Test)
}

func TestCompose_TrialStaysOnLoopbackWithRealSecrets(t *testing.T) {
	compose := readRepoFile(t, "compose.yaml")
	assert.Contains(t, compose, "${OTHRA_PORT:-127.0.0.1:5150}:5150")
	assert.Contains(t, readRepoFile(t, "compose.env.example"), "\nOTHRA_PORT=127.0.0.1:5150\n")
	for _, name := range []string{
		"OTHRA_HTTP_STATE_SECRET", "OTHRA_SECRETS_ENCRYPTION_KEY",
		"POSTGRES_PASSWORD:", "DB_MIGRATOR_PASSWORD", "DB_SERVICE_PASSWORD",
	} {
		assert.Contains(t, compose, "${"+strings.TrimSuffix(name, ":")+":?", "%s must have no default", name)
		assert.NotContains(t, compose, "${"+strings.TrimSuffix(name, ":")+":-", "%s must have no default", name)
	}
}

func loadQuickStart(t *testing.T, override map[string]string) (*Config, error) {
	t.Helper()
	envFile := map[string]string{}
	for line := range strings.Lines(readRepoFile(t, "compose.env.example")) {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && !strings.HasPrefix(k, "#") {
			envFile[k] = v
		}
	}
	maps.Copy(envFile, map[string]string{
		"OTHRA_HTTP_STATE_SECRET":      strings.Repeat("ab", 32),
		"OTHRA_SECRETS_ENCRYPTION_KEY": strings.Repeat("cd", 32),
		"POSTGRES_PASSWORD":            strings.Repeat("01", 32),
		"DB_MIGRATOR_PASSWORD":         strings.Repeat("23", 32),
		"DB_SERVICE_PASSWORD":          strings.Repeat("45", 32),
	})
	maps.Copy(envFile, override)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for k, v := range envFile {
		t.Setenv(k, v)
	}
	ref := regexp.MustCompile(`\$\{(\w+)(?::([-?])([^}]*))?\}`)
	for key, raw := range readCompose(t, "compose.yaml").Services["othra"].Environment {
		value := ref.ReplaceAllStringFunc(raw, func(m string) string {
			sub := ref.FindStringSubmatch(m)
			if v := envFile[sub[1]]; v != "" {
				return v
			}
			if sub[2] == "?" {
				t.Fatalf("compose.yaml requires %s, which the quick start does not set", sub[1])
			}
			return sub[3]
		})
		t.Setenv(key, value)
	}
	return Load(missingPath(t))
}

func TestCompose_QuickStartPassesValidation(t *testing.T) {
	c, err := loadQuickStart(t, nil)
	require.NoError(t, err)

	assert.Equal(t, ModeSelfhosted, c.Mode)
	assert.Equal(t, "http://localhost:5150", c.HTTP.BaseURL)
	assert.Equal(t, MailDriverConsole, c.Mail.Driver)
	assert.False(t, c.Queue.Enabled)
	assert.Equal(t, RateLimitDriverMemory, c.RateLimit.Driver)
	assert.Empty(t, c.Storage.Driver)
	assert.Empty(t, c.Redis.URL)
	assert.Equal(t, "postgres://othra_service:"+strings.Repeat("45", 32)+"@postgres:5432/othra?sslmode=disable", c.Postgres.DSN)
	assert.Equal(t, "postgres://othra_migrator:"+strings.Repeat("23", 32)+"@postgres:5432/othra?sslmode=disable",
		c.Postgres.Migrator.DSN)
	assert.Equal(t, "othra_owner", c.Postgres.Migrator.Role)
}

func TestCompose_WithoutOthraEnvIsProduction(t *testing.T) {
	_, err := loadQuickStart(t, map[string]string{"OTHRA_ENV": ""})
	require.Error(t, err, "production must refuse http://localhost and the console mail driver")

	c, err := loadQuickStart(t, map[string]string{
		"OTHRA_ENV": "", "OTHRA_HTTP_BASE_URL": "https://id.example.com",
		"OTHRA_MAIL_DRIVER": "smtp", "OTHRA_MAIL_FROM": "noreply@example.com", "OTHRA_MAIL_SMTP_HOST": "smtp.example.com",
	})
	require.NoError(t, err)
	assert.True(t, c.Env.IsProduction())
}
