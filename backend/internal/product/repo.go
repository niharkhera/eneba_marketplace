package product

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct{ pool *pgxpool.Pool }

type Detail struct {
	ID            int             `json:"id"`
	Tag           string          `json:"tag"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	Platform      string          `json:"platform"`
	Category      string          `json:"category"`
	Images        []string        `json:"images"`
	Attributes    json.RawMessage `json:"attributes"`
	LowestPrice   string          `json:"lowestPrice"`
	Currency      string          `json:"currency"`
	ListingsCount int             `json:"listingsCount"`
}

type Seller struct {
	ID          int    `json:"id"`
	Handle      string `json:"handle"`
	Name        string `json:"name"`
	Rating      string `json:"rating"`
	RatingCount int    `json:"ratingCount"`
}

type Listing struct {
	ListingID int    `json:"listingId"`
	Seller    Seller `json:"seller"`
	Region    string `json:"region"`
	Price     string `json:"price"`
	Currency  string `json:"currency"`
	Stock     int    `json:"stock"`
}

// GetByTag returns the product detail, or (nil, nil) if not found.
func (r *Repo) GetByTag(ctx context.Context, tag string) (*Detail, error) {
	const sql = `
SELECT p.id, p.tag, p.title, p.description, pl.name, COALESCE(c.tag,''),
  COALESCE((SELECT array_agg(url ORDER BY position) FROM product_image WHERE product_id = p.id), '{}') AS images,
  p.attributes,
  COALESCE((SELECT MIN(price)::text FROM listing WHERE product_id = p.id), '0'),
  (SELECT COUNT(*) FROM listing WHERE product_id = p.id)
FROM product p
JOIN platform pl ON pl.id = p.platform_id
LEFT JOIN category c ON c.id = p.category_id
WHERE p.tag = $1`
	var d Detail
	var attrs []byte
	err := r.pool.QueryRow(ctx, sql, tag).Scan(
		&d.ID, &d.Tag, &d.Title, &d.Description, &d.Platform, &d.Category,
		&d.Images, &attrs, &d.LowestPrice, &d.ListingsCount)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.Attributes = json.RawMessage(attrs)
	d.Currency = "EUR"
	return &d, nil
}

// Listings returns a product's seller offers. found=false means the product is missing.
func (r *Repo) Listings(ctx context.Context, tag, sort string) ([]Listing, bool, error) {
	var pid int
	err := r.pool.QueryRow(ctx, `SELECT id FROM product WHERE tag=$1`, tag).Scan(&pid)
	if err == pgx.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	order := " ORDER BY l.price ASC, l.id ASC "
	if sort == "price_desc" {
		order = " ORDER BY l.price DESC, l.id ASC "
	}

	rows, err := r.pool.Query(ctx, `
SELECT l.id, s.id, s.handle, s.name, s.rating::text, s.rating_count, r.code, l.price::text,
  (SELECT COUNT(*) FROM activation_key k WHERE k.listing_id = l.id AND k.status = 'available')
FROM listing l
JOIN seller s ON s.id = l.seller_id
JOIN region r ON r.id = l.region_id
WHERE l.product_id = $1`+order, pid)
	if err != nil {
		return nil, true, err
	}
	defer rows.Close()

	items := []Listing{}
	for rows.Next() {
		var it Listing
		if err := rows.Scan(&it.ListingID, &it.Seller.ID, &it.Seller.Handle, &it.Seller.Name,
			&it.Seller.Rating, &it.Seller.RatingCount, &it.Region, &it.Price, &it.Stock); err != nil {
			return nil, true, err
		}
		it.Currency = "EUR"
		items = append(items, it)
	}
	return items, true, rows.Err()
}
