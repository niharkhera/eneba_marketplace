package catalog

import (
	"net/http"
	"strconv"

	"eneba/backend/internal/httpx"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct{ repo *Repo }

func New(pool *pgxpool.Pool) *Handler { return &Handler{repo: &Repo{pool: pool}} }

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	f := ParseFilter(r)
	items, total, err := h.repo.ListProducts(r.Context(), f)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "failed to list products")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "page": f.Page, "pageSize": f.PageSize, "total": total,
	})
}

func (h *Handler) Filters(w http.ResponseWriter, r *http.Request) {
	out, err := h.repo.Filters(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "failed to load filters")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// ParseFilter reads query params (shared by catalog and search).
func ParseFilter(r *http.Request) Filter {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	ps, _ := strconv.Atoi(q.Get("pageSize"))
	if ps < 1 || ps > 60 {
		ps = 24
	}
	return Filter{
		Platforms:  q["platform"],
		Regions:    q["region"],
		Categories: q["category"],
		PriceMin:   q.Get("priceMin"),
		PriceMax:   q.Get("priceMax"),
		Q:          q.Get("q"),
		Sort:       q.Get("sort"),
		Page:       page,
		PageSize:   ps,
	}
}
