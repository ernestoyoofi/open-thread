package config

import "testing"

func TestEnvBool(t *testing.T) {
	t.Setenv("S3_PATH_STYLE", "false")
	value, err := envBool("S3_PATH_STYLE", true)
	if err != nil {
		t.Fatalf("envBool returned error: %v", err)
	}
	if value {
		t.Fatal("envBool returned true for false")
	}

	t.Setenv("S3_PATH_STYLE", "not-a-bool")
	if _, err := envBool("S3_PATH_STYLE", true); err == nil {
		t.Fatal("envBool accepted an invalid value")
	}
}

func TestLoadRequiresStorageSettings(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("S3_ENDPOINT", "http://127.0.0.1:9000")
	t.Setenv("S3_PUBLIC_ENDPOINT", "http://localhost:9000")
	t.Setenv("S3_BUCKET", "media")
	t.Setenv("S3_ACCESS_KEY", "key")
	t.Setenv("S3_SECRET_KEY", "")
	t.Setenv("S3_PATH_STYLE", "true")
	t.Setenv("S3_PUBLIC_PATHSTYLE", "false")

	if _, err := Load(); err == nil {
		t.Fatal("Load accepted an empty S3_SECRET_KEY")
	}
}

func TestLoadPublicEndpointIsIndependent(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("S3_ENDPOINT", "http://rustfs:9000/")
	t.Setenv("S3_PUBLIC_ENDPOINT", "https://files.example.com/")
	t.Setenv("S3_BUCKET", "media")
	t.Setenv("S3_ACCESS_KEY", "key")
	t.Setenv("S3_SECRET_KEY", "secret")
	t.Setenv("S3_PATH_STYLE", "true")
	t.Setenv("S3_PUBLIC_PATHSTYLE", "false")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.S3.Endpoint != "http://rustfs:9000" {
		t.Fatalf("internal endpoint = %q", cfg.S3.Endpoint)
	}
	if cfg.S3.PublicEndpoint != "https://files.example.com" {
		t.Fatalf("public endpoint = %q", cfg.S3.PublicEndpoint)
	}
	if cfg.S3.PublicPathStyle {
		t.Fatal("public path style should be false")
	}
	if !cfg.S3.PathStyle {
		t.Fatal("internal path style should be true")
	}
}
