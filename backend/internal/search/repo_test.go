package search

import (
	"context"
	"testing"

	"eneba/backend/internal/catalog"
	"eneba/backend/internal/testutil"
)

// Fuzzy search: a typo'd, partial query still finds the product (pg_trgm) and
// returns a spelling suggestion.
func TestSearch_TypoTolerant(t *testing.T) {
	pool := testutil.NewTestPool(t)
	ctx := context.Background()
	testutil.SeedBasics(t, pool)
	// A few products; only "Cyber Quest" should match the typo.
	testutil.AddProduct(t, pool, 1, "cyber-quest", "Cyber Quest")
	testutil.AddProduct(t, pool, 2, "arctic-ops", "Arctic Ops")
	testutil.AddProduct(t, pool, 3, "pixel-saga", "Pixel Saga")
	testutil.AddListing(t, pool, 1, "15.99", 5, 0)
	testutil.AddListing(t, pool, 2, "25.99", 5, 0)
	testutil.AddListing(t, pool, 3, "21.99", 5, 0)

	repo := &Repo{pool: pool}
	items, suggestion, total, err := repo.Search(ctx, catalog.Filter{Q: "cybr qwest", Page: 1, PageSize: 24})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if total < 1 || len(items) < 1 {
		t.Fatalf("expected at least one match for a typo, got total=%d", total)
	}
	if items[0].Title != "Cyber Quest" {
		t.Fatalf("expected top match 'Cyber Quest', got %q", items[0].Title)
	}
	if items[0].MatchScore == nil {
		t.Fatalf("expected a match score on search results")
	}
	if suggestion != "Cyber Quest" {
		t.Fatalf("expected suggestion 'Cyber Quest', got %q", suggestion)
	}
}

// An exact title query returns the product without suggesting a correction.
func TestSearch_ExactMatchNoSuggestion(t *testing.T) {
	pool := testutil.NewTestPool(t)
	ctx := context.Background()
	testutil.SeedBasics(t, pool)
	testutil.AddProduct(t, pool, 1, "cyber-quest", "Cyber Quest")
	testutil.AddListing(t, pool, 1, "15.99", 5, 0)

	repo := &Repo{pool: pool}
	items, suggestion, _, err := repo.Search(ctx, catalog.Filter{Q: "Cyber Quest", Page: 1, PageSize: 24})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected exactly 1 match, got %d", len(items))
	}
	if suggestion != "" {
		t.Fatalf("expected no suggestion for an exact match, got %q", suggestion)
	}
}
