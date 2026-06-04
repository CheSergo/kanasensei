package dbconfig

import (
	"fmt"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

func ConfigPathForEnv(env string) string {
	return fmt.Sprintf("./config/config.%s.yaml", env)
}

// YAMLConfig loads from config.<env>.yaml, then overlays matching process env vars.
// ReadConfig parses the YAML file and internally calls readEnvVars (same as ReadEnv)—
// adding env tags is what enables overrides; calling ReadEnv again would be redundant.
//
// Env vars (export to override YAML; good for secrets): API_BASE_URL, DB_USER,
// DB_PASSWORD, DB_HOST, DB_PORT, DB_NAME, FRONTEND_BASE_URL,
// SMTP_HOST, SMTP_PORT, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM.
type YAMLConfig struct {
	BaseURL        string `yaml:"base_url" env:"API_BASE_URL" env-default:"http://localhost:4000"`
	FrontendBaseURL string `yaml:"frontend_base_url" env:"FRONTEND_BASE_URL" env-default:"http://localhost:5173"`

	SMTPHost     string `yaml:"smtp_host" env:"SMTP_HOST"`
	SMTPPort     int    `yaml:"smtp_port" env:"SMTP_PORT"` // omit or 0 for default 587 when SMTP_HOST is set
	SMTPUsername string `yaml:"smtp_username" env:"SMTP_USERNAME"`
	SMTPPassword string `yaml:"smtp_password" env:"SMTP_PASSWORD"`
	SMTPFrom     string `yaml:"smtp_from" env:"SMTP_FROM"` // RFC5322 envelope, e.g. "App <noreply@example.com>"

	DBUser         string `yaml:"db_user" env:"DB_USER" env-default:"user"`
	DBUserPassword string `yaml:"db_user_password" env:"DB_PASSWORD" env-default:"pass"`
	Host           string `yaml:"host" env:"DB_HOST" env-default:"host"`
	Port           string `yaml:"port" env:"DB_PORT" env-default:"5432"`
	DBName         string `yaml:"db_name" env:"DB_NAME" env-default:"db"`
}

// DSN returns a PostgreSQL connection URI from DB_* fields only (never API_BASE_URL).
func (c *YAMLConfig) DSN() string {
	return fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBUserPassword, c.Host, c.Port, c.DBName,
	)
}

func MustLoad(env string) *YAMLConfig {
	var c YAMLConfig

	configPath := ConfigPathForEnv(env)

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist: %s", configPath)
	}

	// Parses YAML, then merges environment variables for fields tagged with env:"...".
	if err := cleanenv.ReadConfig(configPath, &c); err != nil {
		log.Fatalf("cannot read config: %s", err)
	}

	return &c
}
