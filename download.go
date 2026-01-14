package planeoui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

// DownloadListingToDir downloads the given listing from IEEE to dir,
// writing <listing>.oui and <listing>.meta.json.
// It overwrites any existing file.
func DownloadListingToDir(ctx context.Context, listing Listing, dir string, opts DownloadOptions) (string, SourceMeta, error) {
	if dir == "" {
		dir = "."
	}
	if !opts.Atomic {
		opts.Atomic = true
	}
	if opts.FileMode == 0 {
		opts.FileMode = 0o644
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", SourceMeta{}, err
	}

	src := OnlineListing(listing, nil)
	rc, meta, err := src.Open(ctx)
	if err != nil {
		return "", SourceMeta{}, err
	}
	defer rc.Close()

	filename := string(listing) + ".oui"
	outPath := filepath.Join(dir, filename)

	tmp, err := os.CreateTemp(dir, filename+".tmp-*")
	if err != nil {
		return "", SourceMeta{}, err
	}
	defer os.Remove(tmp.Name())

	h := sha256.New()
	w := io.MultiWriter(tmp, h)

	n, err := io.Copy(w, rc)
	if err != nil {
		tmp.Close()
		return "", SourceMeta{}, err
	}

	if err := tmp.Chmod(opts.FileMode); err != nil {
		// non-fatal
	}
	if err := tmp.Close(); err != nil {
		return "", SourceMeta{}, err
	}

	if opts.Atomic {
		if err := os.Rename(tmp.Name(), outPath); err != nil {
			return "", SourceMeta{}, err
		}
	} else {
		if err := os.Rename(tmp.Name(), outPath); err != nil {
			return "", SourceMeta{}, err
		}
	}

	meta.Path = outPath
	meta.ByteSize = n
	meta.SHA256 = hex.EncodeToString(h.Sum(nil))
	meta.Format = string(listing)

	metaPath := filepath.Join(dir, string(listing)+".meta.json")
	if b, err := json.MarshalIndent(meta, "", "  "); err == nil {
		_ = os.WriteFile(metaPath, b, opts.FileMode)
	}

	return outPath, meta, nil
}

// UpdateListingInDir currently just re-downloads the listing and
// reports updated=true if successful.
func UpdateListingInDir(ctx context.Context, listing Listing, dir string, opts DownloadOptions) (bool, string, SourceMeta, error) {
	path, meta, err := DownloadListingToDir(ctx, listing, dir, opts)
	if err != nil {
		return false, "", SourceMeta{}, err
	}
	return true, path, meta, nil
}
