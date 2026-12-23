package cart

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct{ pool *pgxpool.Pool }

// Sentinel errors mapped to HTTP codes by the handler.
var (
	ErrCartNotFound    = errors.New("cart_not_found")
	ErrInvalidToken    = errors.New("invalid_cart_token")
	ErrListingNotFound = errors.New("listing_not_found")
)

// StockError carries how many keys are actually available (ADR-0013 stock rule).
type StockError struct{ Available int }

func (e StockError) Error() string { return "insufficient_stock" }

type Item struct {
	CartItemID   int    `json:"cartItemId"`
	ListingID    int    `json:"listingId"`
	ProductTitle string `json:"productTitle"`
	Seller       string `json:"seller"`
	UnitPrice    string `json:"unitPrice"`
	Quantity     int    `json:"quantity"`
	LineTotal    string `json:"lineTotal"`
	Currency     string `json:"currency"`
}

type Cart struct {
	CartID    int    `json:"cartId"`
	Items     []Item `json:"items"`
	Subtotal  string `json:"subtotal"`
	Currency  string `json:"currency"`
	ItemCount int    `json:"itemCount"`
}

func newToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (r *Repo) Create(ctx context.Context) (int, string, error) {
	token := newToken()
	var id int
	err := r.pool.QueryRow(ctx, `INSERT INTO cart (token) VALUES ($1) RETURNING id`, token).Scan(&id)
	return id, token, err
}

// verify loads the cart and checks the caller's token.
func (r *Repo) verify(ctx context.Context, cartID int, token string) error {
	var dbToken string
	err := r.pool.QueryRow(ctx, `SELECT token FROM cart WHERE id=$1`, cartID).Scan(&dbToken)
	if err == pgx.ErrNoRows {
		return ErrCartNotFound
	}
	if err != nil {
		return err
	}
	if token == "" || token != dbToken {
		return ErrInvalidToken
	}
	return nil
}

func (r *Repo) stock(ctx context.Context, listingID int) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM activation_key WHERE listing_id=$1 AND status='available'`, listingID).Scan(&n)
	return n, err
}

// AddItem groups by (cart_id, listing_id) in code (ADR-0013) and enforces stock.
func (r *Repo) AddItem(ctx context.Context, cartID int, token string, listingID, qty int) (*Cart, error) {
	if err := r.verify(ctx, cartID, token); err != nil {
		return nil, err
	}
	var price string
	err := r.pool.QueryRow(ctx, `SELECT price::text FROM listing WHERE id=$1`, listingID).Scan(&price)
	if err == pgx.ErrNoRows {
		return nil, ErrListingNotFound
	}
	if err != nil {
		return nil, err
	}

	var existingID, existingQty int
	err = r.pool.QueryRow(ctx,
		`SELECT id, quantity FROM cart_item WHERE cart_id=$1 AND listing_id=$2`, cartID, listingID).
		Scan(&existingID, &existingQty)
	has := err == nil
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}

	newQty := existingQty + qty
	st, err := r.stock(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if newQty > st {
		return nil, StockError{Available: st}
	}

	if has {
		_, err = r.pool.Exec(ctx, `UPDATE cart_item SET quantity=$1 WHERE id=$2`, newQty, existingID)
	} else {
		_, err = r.pool.Exec(ctx,
			`INSERT INTO cart_item (cart_id, listing_id, quantity, unit_price) VALUES ($1,$2,$3,$4::numeric)`,
			cartID, listingID, qty, price)
	}
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, cartID, token)
}

func (r *Repo) Get(ctx context.Context, cartID int, token string) (*Cart, error) {
	if err := r.verify(ctx, cartID, token); err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, `
SELECT ci.id, ci.listing_id, p.title, s.name, ci.unit_price::text, ci.quantity, (ci.unit_price*ci.quantity)::text
FROM cart_item ci
JOIN listing l ON l.id = ci.listing_id
JOIN product p ON p.id = l.product_id
JOIN seller  s ON s.id = l.seller_id
WHERE ci.cart_id = $1
ORDER BY ci.id`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	c := &Cart{CartID: cartID, Items: []Item{}, Currency: "EUR"}
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.CartItemID, &it.ListingID, &it.ProductTitle, &it.Seller,
			&it.UnitPrice, &it.Quantity, &it.LineTotal); err != nil {
			return nil, err
		}
		it.Currency = "EUR"
		c.Items = append(c.Items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(unit_price*quantity),0)::text, COALESCE(SUM(quantity),0) FROM cart_item WHERE cart_id=$1`,
		cartID).Scan(&c.Subtotal, &c.ItemCount); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repo) UpdateItem(ctx context.Context, cartID int, token string, itemID, qty int) (*Cart, error) {
	if err := r.verify(ctx, cartID, token); err != nil {
		return nil, err
	}
	var listingID int
	err := r.pool.QueryRow(ctx,
		`SELECT listing_id FROM cart_item WHERE id=$1 AND cart_id=$2`, itemID, cartID).Scan(&listingID)
	if err == pgx.ErrNoRows {
		return r.Get(ctx, cartID, token)
	}
	if err != nil {
		return nil, err
	}
	if qty <= 0 {
		if _, err := r.pool.Exec(ctx, `DELETE FROM cart_item WHERE id=$1`, itemID); err != nil {
			return nil, err
		}
		return r.Get(ctx, cartID, token)
	}
	st, err := r.stock(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if qty > st {
		return nil, StockError{Available: st}
	}
	if _, err := r.pool.Exec(ctx, `UPDATE cart_item SET quantity=$1 WHERE id=$2`, qty, itemID); err != nil {
		return nil, err
	}
	return r.Get(ctx, cartID, token)
}

func (r *Repo) DeleteItem(ctx context.Context, cartID int, token string, itemID int) (*Cart, error) {
	if err := r.verify(ctx, cartID, token); err != nil {
		return nil, err
	}
	if _, err := r.pool.Exec(ctx, `DELETE FROM cart_item WHERE id=$1 AND cart_id=$2`, itemID, cartID); err != nil {
		return nil, err
	}
	return r.Get(ctx, cartID, token)
}
