package cart

import (
	"errors"
	"net/http"
	"strconv"

	"eneba/backend/internal/httpx"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct{ repo *Repo }

func New(pool *pgxpool.Pool) *Handler { return &Handler{repo: &Repo{pool: pool}} }

type itemBody struct {
	ListingID int `json:"listingId"`
	Quantity  int `json:"quantity"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	id, token, err := h.repo.Create(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "failed to create cart")
		return
	}
	// Optional first item in the body.
	var body itemBody
	_ = httpx.DecodeJSON(r, &body)
	if body.ListingID != 0 {
		if _, err := h.repo.AddItem(r.Context(), id, token, body.ListingID, qtyOrOne(body.Quantity)); err != nil {
			if h.writeErr(w, err) {
				return
			}
		}
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"cartId": id, "token": token})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	c, err := h.repo.Get(r.Context(), pathInt(r, "cartId"), token(r))
	if h.writeErr(w, err) {
		return
	}
	httpx.WriteJSON(w, http.StatusOK, c)
}

func (h *Handler) AddItem(w http.ResponseWriter, r *http.Request) {
	var body itemBody
	_ = httpx.DecodeJSON(r, &body)
	if body.ListingID == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "listingId is required")
		return
	}
	c, err := h.repo.AddItem(r.Context(), pathInt(r, "cartId"), token(r), body.ListingID, qtyOrOne(body.Quantity))
	if h.writeErr(w, err) {
		return
	}
	httpx.WriteJSON(w, http.StatusOK, c)
}

func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Quantity int `json:"quantity"`
	}
	_ = httpx.DecodeJSON(r, &body)
	c, err := h.repo.UpdateItem(r.Context(), pathInt(r, "cartId"), token(r), pathInt(r, "cartItemId"), body.Quantity)
	if h.writeErr(w, err) {
		return
	}
	httpx.WriteJSON(w, http.StatusOK, c)
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	c, err := h.repo.DeleteItem(r.Context(), pathInt(r, "cartId"), token(r), pathInt(r, "cartItemId"))
	if h.writeErr(w, err) {
		return
	}
	httpx.WriteJSON(w, http.StatusOK, c)
}

// writeErr maps repo errors to the API error envelope. Returns true if it handled an error.
func (h *Handler) writeErr(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrCartNotFound):
		httpx.WriteError(w, http.StatusNotFound, "cart_not_found", "cart not found")
	case errors.Is(err, ErrInvalidToken):
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_cart_token", "invalid cart token")
	case errors.Is(err, ErrListingNotFound):
		httpx.WriteError(w, http.StatusNotFound, "listing_not_found", "listing not found")
	default:
		var se StockError
		if errors.As(err, &se) {
			httpx.WriteErrorExtra(w, http.StatusConflict, "insufficient_stock",
				"not enough keys available", map[string]any{"available": se.Available})
		} else {
			httpx.WriteError(w, http.StatusInternalServerError, "internal", "cart operation failed")
		}
	}
	return true
}

func token(r *http.Request) string { return r.Header.Get("X-Cart-Token") }

func pathInt(r *http.Request, name string) int {
	n, _ := strconv.Atoi(r.PathValue(name))
	return n
}

func qtyOrOne(q int) int {
	if q <= 0 {
		return 1
	}
	return q
}
