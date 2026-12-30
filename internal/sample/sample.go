// Package sample holds the fictional fixture markets shown by the public
// preview edition. It is static data only: nothing here is fetched, updated
// or matched.
package sample

import "strings"

// Market is one fixture row.
type Market struct {
	ID        string  `json:"id"`
	Venue     string  `json:"venue"`
	Title     string  `json:"title"`
	Category  string  `json:"category"`
	YesPrice  float64 `json:"yes_price"`
	NoPrice   float64 `json:"no_price"`
	Spread    float64 `json:"spread"`
	Volume24h float64 `json:"volume_24h"`
	DeltaPP   float64 `json:"delta_pp"`
}

// Markets returns the 10 fixture markets, busiest first.
func Markets() []Market {
	return []Market{
		{"sample-01", "POLY", "Will a Democrat win the 2028 US presidential election?", "Politics", 0.531, 0.469, 0.010, 5_620_000, 2.1},
		{"sample-02", "KALSHI", "Democrat wins 2028 US presidential election?", "Politics", 0.465, 0.535, 0.010, 3_880_000, 1.5},
		{"sample-03", "POLY", "Bitcoin above $120,000 on December 31, 2026?", "Crypto", 0.398, 0.602, 0.010, 3_210_000, -1.2},
		{"sample-04", "KALSHI", "Fed cuts rates at December 2026 meeting?", "Economics", 0.581, 0.419, 0.020, 2_105_000, 3.1},
		{"sample-05", "POLY", "Will the Fed cut rates in December 2026?", "Economics", 0.654, 0.346, 0.010, 1_840_000, 3.4},
		{"sample-06", "KALSHI", "Bitcoin above $120,000 by December 31, 2026?", "Crypto", 0.404, 0.596, 0.020, 1_460_000, -3.6},
		{"sample-07", "POLY", "Ethereum above $5,000 by June 30, 2027?", "Crypto", 0.274, 0.726, 0.020, 924_000, 0.4},
		{"sample-08", "KALSHI", "US CPI above 3.0% for December 2026?", "Economics", 0.337, 0.663, 0.020, 615_000, -0.3},
		{"sample-09", "POLY", "Will humans land on the Moon before 2029?", "Science", 0.174, 0.826, 0.020, 412_000, -0.6},
		{"sample-10", "KALSHI", "Lakers win the 2027 NBA Finals?", "Sports", 0.072, 0.928, 0.010, 288_000, 0.2},
	}
}

// Filter keeps fixtures matching venue ("ALL", "POLY", "KALSHI") and every
// word of query, then truncates to limit (limit <= 0 keeps all).
func Filter(ms []Market, venue, query string, limit int) []Market {
	terms := strings.Fields(strings.ToLower(query))
	var out []Market
	for _, m := range ms {
		if venue != "" && venue != "ALL" && m.Venue != venue {
			continue
		}
		hay := strings.ToLower(m.Title + " " + m.Category)
		ok := true
		for _, t := range terms {
			if !strings.Contains(hay, t) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, m)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
