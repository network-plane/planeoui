package planeoui

import (
	"context"
	"io"
	"os"
	"path/filepath"
)

// fileSource implements DataSource for a local file.
type fileSource struct {
	path string
}

// LocalListing returns a DataSource reading <dir>/<listing>.oui.
// This is the recommended approach for production use. Download listings
// using DownloadListingToDir() first, then use LocalListing() to read them.
func LocalListing(dir string, listing Listing) DataSource {
	filename := string(listing) + ".oui"
	return &fileSource{path: filepath.Join(dir, filename)}
}

func (f *fileSource) Open(ctx context.Context) (io.ReadCloser, SourceMeta, error) {
	_ = ctx

	fi, err := os.Stat(f.path)
	if err != nil {
		return nil, SourceMeta{}, err
	}

	fd, err := os.Open(f.path)
	if err != nil {
		return nil, SourceMeta{}, err
	}

	meta := SourceMeta{
		Kind:         "local-file",
		Path:         f.path,
		ByteSize:     fi.Size(),
		LastModified: fi.ModTime(),
		Format:       filepath.Base(f.path),
	}

	return fd, meta, nil
}

func (f *fileSource) ID() string {
	return "file:" + f.path
}
