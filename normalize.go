package planeoui

import (
	"strings"
	"unicode"
)

// normalizeOUI takes something like "00-11-22", "00:11:22", "001122" and
// returns "001122" (uppercase hex) if valid OUI (6 hex chars).
func normalizeOUI(s string) (string, bool) {
	return normalizeOUIWithLength(s, 6)
}

// normalizeOUIWithLength normalizes an OUI to a specific length (6, 8, or 10 hex chars).
func normalizeOUIWithLength(s string, expectedLen int) (string, bool) {
	var buf []rune
	for _, r := range s {
		switch r {
		case '-', ':', '.', ' ', '\t':
			continue
		default:
			buf = append(buf, r)
		}
	}

	if len(buf) != expectedLen {
		return "", false
	}

	for i, r := range buf {
		if r >= 'a' && r <= 'f' {
			buf[i] = r - 'a' + 'A'
		} else if r >= 'A' && r <= 'F' {
			// ok
		} else if r >= '0' && r <= '9' {
			// ok
		} else {
			return "", false
		}
	}

	return string(buf), true
}

// normalizeMAC takes a MAC in various formats and returns 12 hex chars.
func normalizeMAC(s string) (string, bool) {
	var buf []rune
	for _, r := range s {
		switch r {
		case '-', ':', '.', ' ', '\t':
			continue
		default:
			buf = append(buf, r)
		}
	}

	if len(buf) != 12 {
		return "", false
	}

	for i, r := range buf {
		if r >= 'a' && r <= 'f' {
			buf[i] = r - 'a' + 'A'
		} else if r >= 'A' && r <= 'F' {
			// ok
		} else if r >= '0' && r <= '9' {
			// ok
		} else {
			return "", false
		}
	}

	return string(buf), true
}

func macToOUI(mac string) (string, bool) {
	// First try as a full MAC address (12 hex chars)
	if m, ok := normalizeMAC(mac); ok {
		return m[:6], true
	}
	// If that fails, try as just an OUI (6 hex chars)
	return normalizeOUI(mac)
}

// normalizeCompanyName tries to produce a stable form good for
// matching and indexing.
func normalizeCompanyName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}

	name = strings.ToLower(name)

	// Replace punctuation/symbols with space.
	var b strings.Builder
	for _, r := range name {
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			b.WriteRune(' ')
		} else {
			b.WriteRune(r)
		}
	}
	name = b.String()

	// Collapse whitespace.
	fields := strings.Fields(name)
	if len(fields) == 0 {
		return ""
	}

	// Drop common suffixes at the end (inc, ltd, srl, etc.).
	suffixes := map[string]struct{}{
		"inc":         {},
		"inc.":        {},
		"ltd":         {},
		"ltd.":        {},
		"llc":         {},
		"corp":        {},
		"corp.":       {},
		"corporation": {},
		"gmbh":        {},
		"s.a.":        {},
		"sa":          {},
		"bv":          {},
		"co":          {},
		"co.":         {},
		"company":     {},
		"srl":         {},
		"ag":          {},
		"plc":         {},
	}

	for len(fields) > 0 {
		last := fields[len(fields)-1]
		if _, ok := suffixes[last]; ok {
			fields = fields[:len(fields)-1]
			continue
		}
		break
	}

	if len(fields) == 0 {
		return ""
	}

	return strings.Join(fields, " ")
}
