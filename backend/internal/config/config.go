package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr               string
	DatabaseURL        string
	CORSAllowedOrigins []string
	S3                 S3
}

type S3 struct {
	Endpoint        string
	PublicEndpoint  string
	Region          string
	Bucket          string
	AccessKey       string
	SecretKey       string
	PathStyle       bool
	PublicPathStyle bool
}

func Load() (Config, error) {
	loadEnvFile()

	cfg := Config{
		Addr:        envOr("APP_ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		S3: S3{
			Endpoint:       strings.TrimRight(os.Getenv("S3_ENDPOINT"), "/"),
			PublicEndpoint: strings.TrimRight(os.Getenv("S3_PUBLIC_ENDPOINT"), "/"),
			Region:         envOr("S3_REGION", "us-east-1"),
			Bucket:         os.Getenv("S3_BUCKET"),
			AccessKey:      os.Getenv("S3_ACCESS_KEY"),
			SecretKey:      os.Getenv("S3_SECRET_KEY"),
		},
	}

	origins := envOr("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:4173")
	for _, origin := range strings.Split(origins, ",") {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			cfg.CORSAllowedOrigins = append(cfg.CORSAllowedOrigins, strings.TrimRight(trimmed, "/"))
		}
	}

	var err error
	if cfg.S3.PathStyle, err = envBool("S3_PATH_STYLE", true); err != nil {
		return Config{}, err
	}
	if cfg.S3.PublicPathStyle, err = envBool("S3_PUBLIC_PATHSTYLE", true); err != nil {
		return Config{}, err
	}
	if cfg.S3.PublicEndpoint == "" {
		cfg.S3.PublicEndpoint = cfg.S3.Endpoint
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	var missing []string
	required := map[string]string{
		"DATABASE_URL":  c.DatabaseURL,
		"S3_ENDPOINT":   c.S3.Endpoint,
		"S3_BUCKET":     c.S3.Bucket,
		"S3_ACCESS_KEY": c.S3.AccessKey,
		"S3_SECRET_KEY": c.S3.SecretKey,
	}
	for name, value := range required {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}
	for name, raw := range map[string]string{"S3_ENDPOINT": c.S3.Endpoint, "S3_PUBLIC_ENDPOINT": c.S3.PublicEndpoint} {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("%s must be an absolute http or https URL", name)
		}
	}
	return nil
}

func loadEnvFile() {
	if explicit := os.Getenv("ENV_FILE"); explicit != "" {
		_ = godotenv.Load(explicit)
		return
	}
	for _, candidate := range []string{".env", "../.env", "../../.env"} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			_ = godotenv.Load(candidate)
			return
		}
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envBool(name string, fallback bool) (bool, error) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, errors.New(name + " must be true or false")
	}
	return value, nil
}
