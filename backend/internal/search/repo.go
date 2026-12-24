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

// TrendingTerm is one row of the trending-searches list.
type TrendingTerm struct {
	Term  string  `json:"term"`
	Score float64 `json:"score"`
}

// LogSearch records a normalized search term for trending ranking (best-effort).
func (r *Repo) LogSearch(ctx context.Context, term string) {
	term = strings.ToLower(strings.TrimSpace(term))
	if term == "" {
		return
	}
	_, _ = r.pool.Exec(ctx, `INSERT INTO search_log (term) VALUES ($1)`, term)
}

// Trending returns the top terms by a time-decayed score (half-life 7 days, ADR-0018):
// score = Σ 0.5 ^ (age_days / 7). Recent searches count more; stale ones fade.
func (r *Repo) Trending(ctx context.Context, limit int) ([]TrendingTerm, error) {
	rows, err := r.pool.Query(ctx, `
SELECT term,
       SUM(power(0.5, EXTRACT(EPOCH FROM (now() - searched_at)) / (7 * 86400.0))) AS score
FROM search_log
WHERE searched_at > now() - interval '60 days'
GROUP BY term
ORDER BY score DESC
LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TrendingTerm{}
	for rows.Next() {
		var t TrendingTerm
		if err := rows.Scan(&t.Term, &t.Score); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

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
