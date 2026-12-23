package search

import (
	"net/http"
	"strings"

	"eneba/backend/internal/catalog"
	"eneba/backend/internal/httpx"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct{ repo *Repo }

func New(pool *pgxpool.Pool) *Handler { return &Handler{repo: &Repo{pool: pool}} }

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	f := catalog.ParseFilter(r)
	if strings.TrimSpace(f.Q) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "q is required")
		return
	}
	items, suggestion, total, err := h.repo.Search(r.Context(), f)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "search failed")
		return
	}
	resp := map[string]any{
		"query": f.Q, "items": items, "page": f.Page, "pageSize": f.PageSize, "total": total,
	}
	if suggestion != "" {
		resp["suggestion"] = suggestion
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}
