package search

import (
	"context"
	"fmt"
	"strings"

	"eneba/backend/internal/catalog"
	"eneba/backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct{ pool *pgxpool.Pool }

// Search does typo/partial-tolerant matching (pg_trgm similarity + ILIKE), with the
// same optional filters as the catalog (ADR-0014). Returns items, a suggestion, total.
func (r *Repo) Search(ctx context.Context, f catalog.Filter) ([]model.ProductSummary, string, int, error) {
	var args []any
	args = append(args, f.Q) // $1 = query term
	conds := []string{"(p.title % $1 OR p.title ILIKE '%' || $1 || '%')"}

	addArr := func(col string, vals []string) {
		args = append(args, catalog.LowerAll(vals))
		conds = append(conds, fmt.Sprintf("%s = ANY($%d)", col, len(args)))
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
	where := "WHERE " + strings.Join(conds, " AND ") + " "

	var having []string
	if f.PriceMin != "" {
		args = append(args, f.PriceMin)
		having = append(having, fmt.Sprintf("MIN(l.price) >= $%d::numeric", len(args)))
	}
	if f.PriceMax != "" {
		args = append(args, f.PriceMax)
		having = append(having, fmt.Sprintf("MIN(l.price) <= $%d::numeric", len(args)))
	}
	havingSQL := ""
	if len(having) > 0 {
		havingSQL = "HAVING " + strings.Join(having, " AND ") + " "
	}

	base := catalog.FromJoins + where + catalog.GroupBy + havingSQL

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM (SELECT p.id `+base+`) t`, args...).Scan(&total); err != nil {
		return nil, "", 0, err
	}

	args = append(args, f.PageSize)
	limitPh := len(args)
	args = append(args, f.Offset())
	offsetPh := len(args)

	sql := `SELECT p.id, p.tag, p.title, COALESCE(img.url,''), pl.name, COALESCE(c.tag,''), MIN(l.price)::text, COUNT(DISTINCT l.id), similarity(p.title, $1) ` +
		base +
		` ORDER BY similarity(p.title, $1) DESC, p.created_at DESC, p.id DESC ` +
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", limitPh, offsetPh)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, "", 0, err
	}
	defer rows.Close()

	items := []model.ProductSummary{}
	suggestion := ""
	for rows.Next() {
		var s model.ProductSummary
		var score float64
		if err := rows.Scan(&s.ID, &s.Tag, &s.Title, &s.Cover, &s.Platform, &s.Category, &s.LowestPrice, &s.ListingsCount, &score); err != nil {
			return nil, "", 0, err
		}
		sc := score
		s.MatchScore = &sc
		s.Currency = "EUR"
		if len(items) == 0 && !strings.EqualFold(s.Title, f.Q) {
			suggestion = s.Title // best match differs from the typed query
		}
		items = append(items, s)
	}
	return items, suggestion, total, rows.Err()
}
