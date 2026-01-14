package planeoui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

var (
	onlineWarningOnce sync.Once
)

// OnlineListing returns a DataSource pointing at the IEEE public URL
// for the given listing.
//
// WARNING: Online mode makes direct requests to IEEE servers and should only
// be used occasionally. For production use, download listings locally using
// DownloadListingToDir and use LocalListing instead.
func OnlineListing(listing Listing, client *http.Client) DataSource {
	// Warn once per process about online mode usage
	onlineWarningOnce.Do(func() {
		fmt.Fprintf(os.Stderr, "WARNING [planeoui]: Using online mode. This makes direct requests to IEEE servers.\n")
		fmt.Fprintf(os.Stderr, "WARNING [planeoui]: For production use, download listings with DownloadListingToDir() and use LocalListing() instead.\n")
		fmt.Fprintf(os.Stderr, "WARNING [planeoui]: Online mode should only be used occasionally. Frequent use may be rate-limited.\n\n")
	})
	
	url := listingURL(listing)
	return &httpSource{
		url:    url,
		client: client,
	}
}

type httpSource struct {
	url    string
	client *http.Client
}

func (h *httpSource) Open(ctx context.Context) (io.ReadCloser, SourceMeta, error) {
	client := h.client
	if client == nil {
		client = http.DefaultClient
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.url, nil)
	if err != nil {
		return nil, SourceMeta{}, err
	}

	// Set a User-Agent to avoid being blocked by the server
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, SourceMeta{}, err
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, SourceMeta{}, fmt.Errorf("http source: status %d: %s", resp.StatusCode, string(body))
	}

	meta := SourceMeta{
		Kind:     "http",
		URL:      h.url,
		ByteSize: resp.ContentLength,
	}

	if etag := resp.Header.Get("ETag"); etag != "" {
		meta.ETag = etag
	}
	if lm := resp.Header.Get("Last-Modified"); lm != "" {
		if t, err := time.Parse(time.RFC1123, lm); err == nil {
			meta.LastModified = t
		}
	}

	meta.FetchedAt = time.Now()

	return resp.Body, meta, nil
}

func (h *httpSource) ID() string {
	return "http:" + h.url
}

// listingURL maps a Listing to the IEEE public text listing URL.
func listingURL(listing Listing) string {
	switch listing {
	case ListingMAL:
		// MA-L / OUI-24
		return "https://standards-oui.ieee.org/oui/oui.txt"
	case ListingMAM:
		// MA-M / OUI-28
		return "https://standards-oui.ieee.org/oui28/mam.txt"
	case ListingMAS:
		// MA-S / OUI-36
		return "https://standards-oui.ieee.org/oui36/oui36.txt"
	case ListingCID:
		// Company ID
		return "https://standards-oui.ieee.org/cid/cid.txt"
	default:
		return ""
	}
}
