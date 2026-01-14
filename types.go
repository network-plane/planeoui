package planeoui

import (
	"io/fs"
	"time"
)

// ManufacturerReply is the basic lookup result for an OUI/MAC.
type ManufacturerReply struct {
	OUI          string `json:"oui"`
	Manufacturer string `json:"manufacturer"`
	// Listing indicates which IEEE listing this OUI came from (ma-s, ma-m, ma-l, or cid)
	Listing Listing `json:"listing,omitempty"`
	// SourceType indicates where the data came from: "local-file", "http", or empty if unknown
	SourceType string `json:"source_type,omitempty"`
	// SourceID is the identifier for the data source (file path, URL, etc.)
	SourceID string `json:"source_id,omitempty"`
}

// Suggestion represents a single company name suggestion.
type Suggestion struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Reason string  `json:"reason,omitempty"`
}

// SuggestReply is the result of a company suggestion query.
type SuggestReply struct {
	Query       string       `json:"query"`
	Suggestions []Suggestion `json:"suggestions"`
}

// OUIListReply is the result of querying OUIs for a company.
type OUIListReply struct {
	Query     string              `json:"query"`
	Matches   []ManufacturerReply `json:"matches"`
	MatchedBy string              `json:"matched_by,omitempty"`
}

// Listing identifies a specific IEEE OUI listing.
type Listing string

const (
	ListingMAL Listing = "ma-l"
	ListingMAM Listing = "ma-m"
	ListingMAS Listing = "ma-s"
	ListingCID Listing = "cid"
)

// SuggestOptions controls heuristic suggestion behavior.
type SuggestOptions struct {
	MaxResults            int
	MaxDistance           int
	UseHybridScoring      bool
	NormalizeCompanyNames bool
	MinScore              float64
}

// MatchOptions controls company→OUI matching behavior.
type MatchOptions struct {
	Heuristic   bool
	MaxDistance int
	MinScore    float64
	Normalize   bool
}

// LoadOptions controls how a Resolver loads and indexes data.
type LoadOptions struct {
	Listing            Listing
	NormalizeCompanies bool
	BuildReverseIndex  bool
	Cache              Cache
}

// DownloadOptions controls HTTP → local-file download/update behavior.
type DownloadOptions struct {
	IfNoneMatchETag string
	IfModifiedSince time.Time
	Atomic          bool
	FileMode        fs.FileMode
}
