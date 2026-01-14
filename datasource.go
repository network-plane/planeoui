package planeoui

import (
	"context"
	"io"
	"time"
)

// SourceMeta carries metadata about a data source.
type SourceMeta struct {
	Kind         string    `json:"kind,omitempty"`
	ETag         string    `json:"etag,omitempty"`
	LastModified time.Time `json:"last_modified,omitempty"`
	URL          string    `json:"url,omitempty"`
	Path         string    `json:"path,omitempty"`
	FetchedAt    time.Time `json:"fetched_at,omitempty"`
	SHA256       string    `json:"sha256,omitempty"`
	ByteSize     int64     `json:"byte_size,omitempty"`
	Format       string    `json:"format,omitempty"`
}

// DataSource abstracts "where the data comes from" (local file, HTTP, etc.).
type DataSource interface {
	Open(ctx context.Context) (io.ReadCloser, SourceMeta, error)
	ID() string
}

// Cache is an optional interface for caching parsed data.
type Cache interface {
	Get(key string) ([]byte, bool)
	Put(key string, data []byte) error
}
