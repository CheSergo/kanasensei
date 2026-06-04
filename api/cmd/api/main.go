package main

import (
	"flag"
	"github.com/CheSergo/kanasensei/api/db/dbconfig"
	"github.com/CheSergo/kanasensei/api/internal/data"
	"github.com/CheSergo/kanasensei/api/internal/mailer"
	"log/slog"
	"os"
	"strings"
	"time"
)

type config struct {
	port    int
	env     string
	baseURL string
	db      struct {
		yamlFile     *dbconfig.YAMLConfig
		maxOpenConns int
		maxIdleConns int
		maxIdleTime  time.Duration
	}
	limiter struct {
		rps     float64
		burst   int
		enabled bool
	}
	cors struct {
		trustedOrigins []string
	}
}

var (
	version = "1.0.0"
)

type application struct {
	config config
	logger *slog.Logger
	models data.Models
	mailer mailer.Sender
}

func main() {
	var cfg config
	baseURLOverride := ""

	flag.IntVar(&cfg.port, "port", 4000, "HTTP network address")
	flag.StringVar(&cfg.env, "env", "development", "Environment (development|staging|production)")
	flag.StringVar(&baseURLOverride, "domain", "", "Override API base URL (YAML: base_url; empty keeps YAML value)")

	flag.IntVar(&cfg.db.maxOpenConns, "db-max-open-conns", 25, "PostgreSQL max open connections")
	flag.IntVar(&cfg.db.maxIdleConns, "db-max-idle-conns", 25, "PostgreSQL max idle connections")
	flag.DurationVar(&cfg.db.maxIdleTime, "db-max-idle-time", 15*time.Minute, "PostgreSQL max connection idle time")

	flag.Float64Var(&cfg.limiter.rps, "limiter-rps", 2, "Rate limiter maximum requests per second")
	flag.IntVar(&cfg.limiter.burst, "limiter-burst", 4, "Rate limiter maximum burst")
	flag.BoolVar(&cfg.limiter.enabled, "limiter-enabled", true, "Enable rate limiter")

	flag.Func("cors-trusted-origins", "Trusted CORS origins (space separated)", func(val string) error {
		val = strings.TrimSpace(val)
		// Dockerfile exec-form / env files sometimes embed quotes — strip so Origin header matches exactly.
		val = strings.Trim(val, "'\"")
		parts := strings.Fields(val)
		for i := range parts {
			parts[i] = strings.Trim(parts[i], "'\"")
		}
		cfg.cors.trustedOrigins = parts
		return nil
	})

	flag.Parse()

	cfg.db.yamlFile = dbconfig.MustLoad(cfg.env)
	cfg.baseURL = cfg.db.yamlFile.BaseURL
	if strings.TrimSpace(baseURLOverride) != "" {
		cfg.baseURL = strings.TrimSpace(baseURLOverride)
	}

	// logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}))

	conn, err := ConnectToDatabase(&cfg)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer conn.Close()
	logger.Info("database connection pool established", "base_url", cfg.baseURL)

	mail, err := mailer.New(mailer.Config{
		Logger:          logger,
		FrontendBaseURL: cfg.db.yamlFile.FrontendBaseURL,
		SMTPHost:        cfg.db.yamlFile.SMTPHost,
		SMTPPort:        cfg.db.yamlFile.SMTPPort,
		SMTPUsername:    cfg.db.yamlFile.SMTPUsername,
		SMTPPassword:    cfg.db.yamlFile.SMTPPassword,
		SMTPFrom:        cfg.db.yamlFile.SMTPFrom,
	})
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	if strings.EqualFold(strings.TrimSpace(cfg.env), "production") && strings.TrimSpace(cfg.db.yamlFile.SMTPHost) == "" {
		logger.Warn("SMTP_HOST is empty in production: activation links are only logged, not emailed")
	}

	// app
	app := application{
		config: cfg,
		logger: logger,
		models: data.NewModel(conn),
		mailer: mail,
	}

	// Http server
	err = app.serve()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
