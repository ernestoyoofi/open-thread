package storage

import (
	"testing"

	"open-thread/backend/internal/config"
)

func TestPublicURL(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.S3
		key  string
		want string
	}{
		{
			name: "path style uses public endpoint and bucket segment",
			cfg:  config.S3{Endpoint: "http://rustfs:9000", PublicEndpoint: "http://localhost:9000", Bucket: "threads", PublicPathStyle: true},
			key:  "media/7/abc.png",
			want: "http://localhost:9000/threads/media/7/abc.png",
		},
		{
			name: "virtual host style puts bucket in hostname",
			cfg:  config.S3{Endpoint: "http://rustfs:9000", PublicEndpoint: "https://cdn.example.com", Bucket: "threads", PublicPathStyle: false},
			key:  "media/7/abc.png",
			want: "https://threads.cdn.example.com/media/7/abc.png",
		},
		{
			name: "virtual host style keeps port",
			cfg:  config.S3{Endpoint: "http://rustfs:9000", PublicEndpoint: "http://localhost:9000/", Bucket: "threads", PublicPathStyle: false},
			key:  "media/7/abc.png",
			want: "http://threads.localhost:9000/media/7/abc.png",
		},
		{
			name: "path style keeps endpoint base path",
			cfg:  config.S3{PublicEndpoint: "https://files.example.com/s3", Bucket: "threads", PublicPathStyle: true},
			key:  "/media/7/abc.png",
			want: "https://files.example.com/s3/threads/media/7/abc.png",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &Store{cfg: tt.cfg}
			if got := store.PublicURL(tt.key); got != tt.want {
				t.Fatalf("PublicURL(%q) = %q, want %q", tt.key, got, tt.want)
			}
		})
	}
}
