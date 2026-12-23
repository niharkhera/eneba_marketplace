package product

import (
	"net/http"

	"eneba/backend/internal/httpx"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct{ repo *Repo }

func New(pool *pgxpool.Pool) *Handler { return &Handler{repo: &Repo{pool: pool}} }

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	d, err := h.repo.GetByTag(r.Context(), r.PathValue("productTag"))
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "failed to load product")
		return
	}
	if d == nil {
		httpx.WriteError(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, d)
}

func (h *Handler) Listings(w http.ResponseWriter, r *http.Request) {
	items, found, err := h.repo.Listings(r.Context(), r.PathValue("productTag"), r.URL.Query().Get("sort"))
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "failed to load listings")
		return
	}
	if !found {
		httpx.WriteError(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
