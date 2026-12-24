package cart

import (
	"context"
	"errors"
	"testing"

	"eneba/backend/internal/testutil"
)

// Rule 1 (ADR-0013): adding the same listing twice groups into one line, summing quantity.
func TestAddItem_GroupsSameListing(t *testing.T) {
	pool := testutil.NewTestPool(t)
	ctx := context.Background()
	testutil.SeedBasics(t, pool)
	testutil.AddProduct(t, pool, 1, "cyber-quest", "Cyber Quest")
	lid := testutil.AddListing(t, pool, 1, "19.99", 25, 0)

	repo := &Repo{pool: pool}
	cartID, token, err := repo.Create(ctx)
	if err != nil {
		t.Fatalf("create cart: %v", err)
	}

	if _, err := repo.AddItem(ctx, cartID, token, int(lid), 2); err != nil {
		t.Fatalf("first add: %v", err)
	}
	c, err := repo.AddItem(ctx, cartID, token, int(lid), 3)
	if err != nil {
		t.Fatalf("second add: %v", err)
	}

	if len(c.Items) != 1 {
		t.Fatalf("expected 1 grouped line, got %d", len(c.Items))
	}
	if c.Items[0].Quantity != 5 {
		t.Fatalf("expected quantity 5, got %d", c.Items[0].Quantity)
	}
	if c.ItemCount != 5 {
		t.Fatalf("expected itemCount 5, got %d", c.ItemCount)
	}
}

// Rule 2 (ADR-0013): a cart cannot exceed available stock.
func TestAddItem_StockLimit(t *testing.T) {
	pool := testutil.NewTestPool(t)
	ctx := context.Background()
	testutil.SeedBasics(t, pool)
	testutil.AddProduct(t, pool, 1, "cyber-quest", "Cyber Quest")
	lid := testutil.AddListing(t, pool, 1, "19.99", 3, 0) // only 3 keys

	repo := &Repo{pool: pool}
	cartID, token, _ := repo.Create(ctx)

	_, err := repo.AddItem(ctx, cartID, token, int(lid), 5) // ask for 5
	var se StockError
	if !errors.As(err, &se) {
		t.Fatalf("expected StockError, got %v", err)
	}
	if se.Available != 3 {
		t.Fatalf("expected available 3, got %d", se.Available)
	}
}

// Rule 3 (ADR-0013): stock counts only keys whose status is 'available'.
func TestStock_IgnoresNonAvailableKeys(t *testing.T) {
	pool := testutil.NewTestPool(t)
	ctx := context.Background()
	testutil.SeedBasics(t, pool)
	testutil.AddProduct(t, pool, 1, "cyber-quest", "Cyber Quest")
	lid := testutil.AddListing(t, pool, 1, "19.99", 2, 3) // 2 available, 3 sold

	repo := &Repo{pool: pool}
	got, err := repo.stock(ctx, int(lid))
	if err != nil {
		t.Fatalf("stock: %v", err)
	}
	if got != 2 {
		t.Fatalf("expected stock 2 (sold keys ignored), got %d", got)
	}
}
