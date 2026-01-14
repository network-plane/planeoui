package planeoui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/network-plane/textscore"
)

var (
	// ErrNotFound is returned when no matching OUI/company is found.
	ErrNotFound = errors.New("planeoui: not found")
)

// LookupMAC returns the ManufacturerReply for the given MAC (any common format).
// For full MAC addresses, it performs hierarchical lookup:
// 1. MA-S (OUI-36, 5 bytes / 10 hex chars) - most specific
// 2. MA-M (OUI-28, 4 bytes / 8 hex chars) - medium specificity
// 3. MA-L (OUI-24, 3 bytes / 6 hex chars) - least specific
// This ensures the most accurate manufacturer information is returned.
func (r *Resolver) LookupMAC(mac string) (ManufacturerReply, error) {
	return r.LookupMACDebug(mac, nil)
}

// LookupMACDebug performs the same lookup as LookupMAC but allows debug output.
// If debugFn is provided, it will be called for each lookup attempt.
func (r *Resolver) LookupMACDebug(mac string, debugFn func(listing string, oui string, found bool)) (ManufacturerReply, error) {
	if r == nil || r.byOUI == nil {
		return ManufacturerReply{}, errors.New("planeoui: resolver not initialized")
	}

	// Try to normalize as full MAC address first
	if normalized, ok := normalizeMAC(mac); ok {
		// Hierarchical lookup: try most specific first
		// MA-S: 5 bytes (10 hex chars)
		if len(normalized) >= 10 {
			ouiMAS := normalized[:10]
			if rep, ok := r.byOUI[ouiMAS]; ok {
				if debugFn != nil {
					debugFn("ma-s", ouiMAS, true)
				}
				return rep, nil
			}
			if debugFn != nil {
				debugFn("ma-s", ouiMAS, false)
			}
		}
		// MA-M: 4 bytes (8 hex chars)
		if len(normalized) >= 8 {
			ouiMAM := normalized[:8]
			if rep, ok := r.byOUI[ouiMAM]; ok {
				if debugFn != nil {
					debugFn("ma-m", ouiMAM, true)
				}
				return rep, nil
			}
			if debugFn != nil {
				debugFn("ma-m", ouiMAM, false)
			}
		}
		// MA-L: 3 bytes (6 hex chars)
		ouiMAL := normalized[:6]
		if rep, ok := r.byOUI[ouiMAL]; ok {
			if debugFn != nil {
				debugFn("ma-l", ouiMAL, true)
			}
			return rep, nil
		}
		if debugFn != nil {
			debugFn("ma-l", ouiMAL, false)
		}
		return ManufacturerReply{}, ErrNotFound
	}

	// Not a full MAC, try as OUI (3 bytes / 6 hex chars)
	oui, ok := normalizeOUI(mac)
	if !ok {
		return ManufacturerReply{}, fmt.Errorf("planeoui: invalid MAC %q", mac)
	}

	if rep, ok := r.byOUI[oui]; ok {
		if debugFn != nil {
			debugFn("ma-l", oui, true)
		}
		return rep, nil
	}

	if debugFn != nil {
		debugFn("ma-l", oui, false)
	}
	return ManufacturerReply{}, ErrNotFound
}

// LookupMACJSON returns the JSON-encoded ManufacturerReply for the given MAC.
func (r *Resolver) LookupMACJSON(mac string) ([]byte, error) {
	rep, err := r.LookupMAC(mac)
	if err != nil {
		return nil, err
	}
	return json.Marshal(rep)
}

// LookupMACWithSource is a convenience wrapper that builds a Resolver from
// the given DataSource and then performs a MAC lookup.
func LookupMACWithSource(ctx context.Context, mac string, src DataSource, loadOpts LoadOptions) (ManufacturerReply, error) {
	res, err := NewResolver(ctx, src, loadOpts)
	if err != nil {
		return ManufacturerReply{}, err
	}
	return res.LookupMAC(mac)
}

// SuggestCompanies returns heuristic suggestions for company names.
func (r *Resolver) SuggestCompanies(query string, opts SuggestOptions) (SuggestReply, error) {
	if r == nil || len(r.canonicalName) == 0 {
		return SuggestReply{}, errors.New("planeoui: resolver has no company data")
	}

	candidates := make([]string, 0, len(r.canonicalName))
	for _, name := range r.canonicalName {
		candidates = append(candidates, name)
	}

	tsOpts := textscore.Options{
		Normalize:         true,
		CaseFold:          true,
		StripPunct:        true,
		CollapseSpace:     true,
		DropCompanySuffix: true,
		MaxDistance:       opts.MaxDistance,
	}

	metric := textscore.MetricJaccard
	if opts.UseHybridScoring {
		metric = textscore.MetricHybrid
		tsOpts.Weights = map[textscore.Metric]float64{
			textscore.MetricJaccard:     0.4,
			textscore.MetricDice:        0.3,
			textscore.MetricLevenshtein: 0.3,
		}
	}

	scored := textscore.Rank(query, candidates, metric, tsOpts)

	maxResults := opts.MaxResults
	if maxResults <= 0 || maxResults > len(scored) {
		maxResults = len(scored)
	}
	minScore := opts.MinScore
	if minScore < 0 {
		minScore = 0
	}

	suggestions := make([]Suggestion, 0, maxResults)
	for _, s := range scored {
		if len(suggestions) >= maxResults {
			break
		}
		if s.Score < minScore {
			continue
		}
		suggestions = append(suggestions, Suggestion{
			Name:   s.Value,
			Score:  s.Score,
			Reason: string(metric),
		})
	}

	return SuggestReply{
		Query:       query,
		Suggestions: suggestions,
	}, nil
}

// SuggestCompaniesWithSource builds a Resolver from src and then calls SuggestCompanies.
func SuggestCompaniesWithSource(ctx context.Context, query string, src DataSource, loadOpts LoadOptions, opts SuggestOptions) (SuggestReply, error) {
	res, err := NewResolver(ctx, src, loadOpts)
	if err != nil {
		return SuggestReply{}, err
	}
	return res.SuggestCompanies(query, opts)
}

// OUIsForCompany returns all OUIs for a company, in exact or heuristic mode.
func (r *Resolver) OUIsForCompany(name string, opts MatchOptions) (OUIListReply, error) {
	if r == nil || r.byNormName == nil {
		return OUIListReply{}, errors.New("planeoui: resolver has no company data")
	}

	if name == "" {
		return OUIListReply{}, fmt.Errorf("planeoui: empty company name")
	}

	if !opts.Heuristic {
		return r.ouisExact(name)
	}

	return r.ouisHeuristic(name, opts)
}

func (r *Resolver) ouisExact(name string) (OUIListReply, error) {
	norm := normalizeCompanyName(name)
	ouis, ok := r.byNormName[norm]
	if !ok || len(ouis) == 0 {
		return OUIListReply{}, ErrNotFound
	}

	display := r.canonicalName[norm]
	if display == "" {
		display = name
	}

	matches := make([]ManufacturerReply, 0, len(ouis))
	for _, oui := range ouis {
		if rep, ok := r.byOUI[oui]; ok {
			matches = append(matches, rep)
		} else {
			matches = append(matches, ManufacturerReply{
				OUI:          oui,
				Manufacturer: display,
			})
		}
	}

	return OUIListReply{
		Query:     name,
		Matches:   matches,
		MatchedBy: "exact-normalized",
	}, nil
}

func (r *Resolver) ouisHeuristic(name string, opts MatchOptions) (OUIListReply, error) {
	tsOpts := textscore.Options{
		Normalize:         true,
		CaseFold:          true,
		StripPunct:        true,
		CollapseSpace:     true,
		DropCompanySuffix: true,
		MaxDistance:       opts.MaxDistance,
	}
	metric := textscore.MetricHybrid
	if opts.MinScore <= 0 {
		opts.MinScore = 0.5
	}

	candidates := make([]string, 0, len(r.canonicalName))
	for _, display := range r.canonicalName {
		candidates = append(candidates, display)
	}

	scored := textscore.Rank(name, candidates, metric, tsOpts)
	if len(scored) == 0 {
		return OUIListReply{}, ErrNotFound
	}

	used := make(map[string]bool)
	var matches []ManufacturerReply

	for _, s := range scored {
		if s.Score < opts.MinScore {
			continue
		}
		norm, ok := r.displayToNorm[s.Value]
		if !ok {
			continue
		}
		ouis := r.byNormName[norm]
		for _, oui := range ouis {
			if used[oui] {
				continue
			}
			used[oui] = true
			if rep, ok := r.byOUI[oui]; ok {
				matches = append(matches, rep)
			} else {
				matches = append(matches, ManufacturerReply{
					OUI:          oui,
					Manufacturer: s.Value,
				})
			}
		}
	}

	if len(matches) == 0 {
		return OUIListReply{}, ErrNotFound
	}

	return OUIListReply{
		Query:     name,
		Matches:   matches,
		MatchedBy: "heuristic",
	}, nil
}

// OUIsForCompanyWithSource builds a Resolver from src and calls OUIsForCompany.
func OUIsForCompanyWithSource(ctx context.Context, name string, src DataSource, loadOpts LoadOptions, opts MatchOptions) (OUIListReply, error) {
	res, err := NewResolver(ctx, src, loadOpts)
	if err != nil {
		return OUIListReply{}, err
	}
	return res.OUIsForCompany(name, opts)
}
