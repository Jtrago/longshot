package sample

import "testing"

func TestFixtures(t *testing.T) {
	ms := Markets()
	if len(ms) != 10 {
		t.Fatalf("want 10 fixtures, got %d", len(ms))
	}
	poly, kal := 0, 0
	for i, m := range ms {
		if m.Venue == "POLY" {
			poly++
		} else if m.Venue == "KALSHI" {
			kal++
		}
		if m.YesPrice <= 0 || m.YesPrice >= 1 || d(m.YesPrice+m.NoPrice-1) > 1e-9 {
			t.Errorf("fixture %d prices inconsistent: %+v", i, m)
		}
		if i > 0 && ms[i-1].Volume24h < m.Volume24h {
			t.Error("fixtures should be sorted by volume")
		}
	}
	if poly != 5 || kal != 5 {
		t.Fatalf("venue split %d/%d", poly, kal)
	}
}

func d(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func TestFilter(t *testing.T) {
	ms := Markets()
	if got := Filter(ms, "POLY", "", 0); len(got) != 5 {
		t.Fatalf("venue filter: %d", len(got))
	}
	if got := Filter(ms, "ALL", "bitcoin", 0); len(got) != 2 {
		t.Fatalf("query filter: %d", len(got))
	}
	if got := Filter(ms, "ALL", "", 3); len(got) != 3 {
		t.Fatalf("limit: %d", len(got))
	}
	if got := Filter(ms, "KALSHI", "ethereum", 0); len(got) != 0 {
		t.Fatalf("empty result expected: %d", len(got))
	}
}
