package planeoui

import (
	"bufio"
	"context"
	"fmt"
	"strings"
)

// Resolver holds parsed OUI data and indexes for fast lookup.
type Resolver struct {
	byOUI         map[string]ManufacturerReply // OUI -> reply
	byNormName    map[string][]string          // normalized name -> []OUI
	canonicalName map[string]string            // normalized name -> display name
	displayToNorm map[string]string            // display name -> normalized
	// sourceInfo tracks metadata for each listing
	sourceInfo map[Listing]SourceMeta
}

// NewResolver creates a new Resolver from a single DataSource.
func NewResolver(ctx context.Context, src DataSource, opts LoadOptions) (*Resolver, error) {
	if src == nil {
		return nil, fmt.Errorf("NewResolver: nil DataSource")
	}
	return loadFromSource(ctx, map[Listing]DataSource{opts.Listing: src}, opts)
}

// NewMultiResolver creates a Resolver from multiple listings/sources.
func NewMultiResolver(ctx context.Context, sources map[Listing]DataSource, opts LoadOptions) (*Resolver, error) {
	if len(sources) == 0 {
		return nil, fmt.Errorf("NewMultiResolver: no sources")
	}
	return loadFromSource(ctx, sources, opts)
}

func loadFromSource(ctx context.Context, sources map[Listing]DataSource, opts LoadOptions) (*Resolver, error) {
	_ = ctx // reserved for future use (timeouts, cancellation)

	r := &Resolver{
		byOUI:         make(map[string]ManufacturerReply),
		byNormName:    make(map[string][]string),
		canonicalName: make(map[string]string),
		displayToNorm: make(map[string]string),
		sourceInfo:    make(map[Listing]SourceMeta),
	}

	var loadedCount int
	var lastErr error

	for listing, src := range sources {
		if src == nil {
			continue
		}

		rc, meta, err := src.Open(ctx)
		if err != nil {
			// For missing files, continue with other sources
			// This allows partial loading (e.g., MA-L exists but MA-S doesn't)
			lastErr = fmt.Errorf("failed to open %s: %w", listing, err)
			continue
		}

		// Store source metadata for this listing
		r.sourceInfo[listing] = meta

		scanner := bufio.NewScanner(rc)
		for scanner.Scan() {
			line := scanner.Text()
			parseIEEETextLine(line, listing, meta, opts, r)
		}
		_ = rc.Close()

		if err := scanner.Err(); err != nil {
			lastErr = fmt.Errorf("error reading %s: %w", listing, err)
			continue
		}

		loadedCount++
	}

	// If no sources were successfully loaded, return an error
	if loadedCount == 0 {
		if lastErr != nil {
			return nil, fmt.Errorf("failed to load any data sources: %w", lastErr)
		}
		return nil, fmt.Errorf("no valid data sources provided")
	}

	// If we loaded at least one source, return the resolver
	// (partial loading is acceptable - user can still do lookups with available data)
	return r, nil
}

func parseIEEETextLine(line string, listing Listing, meta SourceMeta, opts LoadOptions, r *Resolver) {
	if !strings.Contains(line, "(hex)") {
		return
	}

	idxHex := strings.Index(line, "(hex)")
	if idxHex < 0 {
		return
	}

	left := line[:idxHex]
	right := line[idxHex+len("(hex)"):]
	leftFields := strings.Fields(left)
	if len(leftFields) == 0 {
		return
	}

	ouiToken := leftFields[len(leftFields)-1]
	
	// Determine expected OUI length based on listing type
	var expectedLen int
	switch listing {
	case ListingMAS:
		expectedLen = 10 // 5 bytes = 10 hex chars
	case ListingMAM:
		expectedLen = 8 // 4 bytes = 8 hex chars
	case ListingMAL, ListingCID:
		expectedLen = 6 // 3 bytes = 6 hex chars
	default:
		expectedLen = 6
	}
	
	oui, ok := normalizeOUIWithLength(ouiToken, expectedLen)
	if !ok {
		return
	}

	// Name is between "(hex)" and "(base 16)" if present, else rest of line.
	namePart := right
	if idxBase := strings.Index(right, "(base 16)"); idxBase >= 0 {
		namePart = right[:idxBase]
	}
	name := strings.TrimSpace(namePart)
	if name == "" {
		return
	}

	// Insert into OUI -> Manufacturer map (first wins).
	// More specific listings (MA-S, MA-M) override less specific ones (MA-L)
	sourceID := meta.Path
	if meta.URL != "" {
		sourceID = meta.URL
	}

	if existing, exists := r.byOUI[oui]; !exists {
		// New OUI - add with metadata
		r.byOUI[oui] = ManufacturerReply{
			OUI:          oui,
			Manufacturer: name,
			Listing:      listing,
			SourceType:   meta.Kind,
			SourceID:     sourceID,
		}
	} else {
		// OUI already exists - only override if this listing is more specific
		// MA-S > MA-M > MA-L > CID
		shouldOverride := false
		if listing == ListingMAS && existing.Listing != ListingMAS {
			shouldOverride = true
		} else if listing == ListingMAM && existing.Listing != ListingMAS && existing.Listing != ListingMAM {
			shouldOverride = true
		} else if listing == ListingMAL && existing.Listing == ListingCID {
			shouldOverride = true
		}

		if shouldOverride {
			r.byOUI[oui] = ManufacturerReply{
				OUI:          oui,
				Manufacturer: name,
				Listing:      listing,
				SourceType:   meta.Kind,
				SourceID:     sourceID,
			}
		}
	}

	if !opts.NormalizeCompanies {
		return
	}

	norm := normalizeCompanyName(name)
	if norm == "" {
		return
	}

	if _, exists := r.canonicalName[norm]; !exists {
		r.canonicalName[norm] = name
	}
	if _, exists := r.displayToNorm[name]; !exists {
		r.displayToNorm[name] = norm
	}

	// Append OUI to name index, avoiding duplicates.
	list := r.byNormName[norm]
	for _, existing := range list {
		if existing == oui {
			return
		}
	}
	r.byNormName[norm] = append(list, oui)
}
