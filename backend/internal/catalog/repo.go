package catalog

import (
	"context"
	"fmt"
	"strings"

	"eneba/backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct{ pool *pgxpool.Pool }

// Filter holds catalog/search query options (shared via ParseFilter).
type Filter struct {
	Platforms  []string
	Regions    []string
	Categories []string
	PriceMin   string
	PriceMax   string
	Q          string
	Sort       string
	Page       int
	PageSize   int
}

func (f Filter) Offset() int { return (f.Page - 1) * f.PageSize }

const FromJoins = `
FROM product p
JOIN platform pl ON pl.id = p.platform_id
LEFT JOIN category c ON c.id = p.category_id
JOIN listing  l  ON l.product_id = p.id
JOIN region   r  ON r.id = l.region_id
LEFT JOIN LATERAL (
  SELECT url FROM product_image pi WHERE pi.product_id = p.id ORDER BY position LIMIT 1
) img ON true
`

const GroupBy = ` GROUP BY p.id, p.tag, p.title, img.url, pl.name, c.tag, p.created_at `

// WhereClause builds platform/region/category/q conditions, appending args in order.
func WhereClause(f Filter, args *[]any) string {
	var conds []string
	addArr := func(col string, vals []string) {
		*args = append(*args, LowerAll(vals))
		conds = append(conds, fmt.Sprintf("%s = ANY($%d)", col, len(*args)))
	}
	if len(f.Platforms) > 0 {
		addArr("lower(pl.name)", f.Platforms)
	}
	if len(f.Regions) > 0 {
		addArr("lower(r.code)", f.Regions)
	}
	if len(f.Categories) > 0 {
		addArr("lower(c.tag)", f.Categories)
	}
	if f.Q != "" {
		*args = append(*args, f.Q)
		conds = append(conds, fmt.Sprintf("p.title ILIKE '%%' || $%d || '%%'", len(*args)))
	}
	if len(conds) == 0 {
		return ""
	}
	return "WHERE " + strings.Join(conds, " AND ") + " "
}

// HavingClause filters on the aggregated lowest price.
func HavingClause(f Filter, args *[]any) string {
	var conds []string
	if f.PriceMin != "" {
		*args = append(*args, f.PriceMin)
		conds = append(conds, fmt.Sprintf("MIN(l.price) >= $%d::numeric", len(*args)))
	}
	if f.PriceMax != "" {
		*args = append(*args, f.PriceMax)
		conds = append(conds, fmt.Sprintf("MIN(l.price) <= $%d::numeric", len(*args)))
	}
	if len(conds) == 0 {
		return ""
	}
	return "HAVING " + strings.Join(conds, " AND ") + " "
}

func OrderClause(sort string) string {
	switch sort {
	case "price_asc":
		return " ORDER BY MIN(l.price) ASC, p.id DESC "
	case "price_desc":
		return " ORDER BY MIN(l.price) DESC, p.id DESC "
	case "name":
		return " ORDER BY p.title ASC, p.id DESC "
	default: // newest
		return " ORDER BY p.created_at DESC, p.id DESC "
	}
}

func LowerAll(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = strings.ToLower(s)
	}
	return out
}

func (r *Repo) ListProducts(ctx context.Context, f Filter) ([]model.ProductSummary, int, error) {
	var args []any
	where := WhereClause(f, &args)
	having := HavingClause(f, &args)
	base := FromJoins + where + GroupBy + having

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM (SELECT p.id `+base+`) t`, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.PageSize)
	limitPh := len(args)
	args = append(args, f.Offset())
	offsetPh := len(args)

	sql := `SELECT p.id, p.tag, p.title, COALESCE(img.url,''), pl.name, COALESCE(c.tag,''), MIN(l.price)::text, COUNT(DISTINCT l.id) ` +
		base + OrderClause(f.Sort) + fmt.Sprintf(" LIMIT $%d OFFSET $%d", limitPh, offsetPh)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.ProductSummary{}
	for rows.Next() {
		var s model.ProductSummary
		if err := rows.Scan(&s.ID, &s.Tag, &s.Title, &s.Cover, &s.Platform, &s.Category, &s.LowestPrice, &s.ListingsCount); err != nil {
			return nil, 0, err
		}
		s.Currency = "EUR"
		items = append(items, s)
	}
	return items, total, rows.Err()
}

func (r *Repo) Filters(ctx context.Context) (map[string]any, error) {
	platforms, err := scanStrings(ctx, r.pool, `SELECT name FROM platform ORDER BY name`)
	if err != nil {
		return nil, err
	}
	regions, err := scanStrings(ctx, r.pool, `SELECT code FROM region ORDER BY code`)
	if err != nil {
		return nil, err
	}
	catRows, err := r.pool.Query(ctx, `SELECT tag, name FROM category ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer catRows.Close()
	categories := []map[string]string{}
	for catRows.Next() {
		var tag, name string
		if err := catRows.Scan(&tag, &name); err != nil {
			return nil, err
		}
		categories = append(categories, map[string]string{"tag": tag, "name": name})
	}

	var min, max string
	if err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(MIN(price),0)::text, COALESCE(MAX(price),0)::text FROM listing`).Scan(&min, &max); err != nil {
		return nil, err
	}

	return map[string]any{
		"platforms":  platforms,
		"regions":    regions,
		"categories": categories,
		"priceRange": map[string]string{"min": min, "max": max, "currency": "EUR"},
	}, nil
}

func scanStrings(ctx context.Context, pool *pgxpool.Pool, sql string) ([]string, error) {
	rows, err := pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
