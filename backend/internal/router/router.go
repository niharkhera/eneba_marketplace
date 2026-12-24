// Package router wires HTTP routes to the module handlers.
package router

import (
	"net/http"

	"eneba/backend/internal/cart"
	"eneba/backend/internal/catalog"
	"eneba/backend/internal/httpx"
	"eneba/backend/internal/product"
	"eneba/backend/internal/search"

	"github.com/jackc/pgx/v5/pgxpool"
)

func New(pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	cat := catalog.New(pool)
	mux.HandleFunc("GET /api/v1/products", cat.ListProducts)
	mux.HandleFunc("GET /api/v1/filters", cat.Filters)

	srch := search.New(pool)
	mux.HandleFunc("GET /api/v1/search", srch.Search)
	mux.HandleFunc("GET /api/v1/search/trending", srch.Trending)

	prod := product.New(pool)
	mux.HandleFunc("GET /api/v1/products/{productTag}", prod.Get)
	mux.HandleFunc("GET /api/v1/products/{productTag}/listings", prod.Listings)

	c := cart.New(pool)
	mux.HandleFunc("POST /api/v1/carts", c.Create)
	mux.HandleFunc("GET /api/v1/carts/{cartId}", c.Get)
	mux.HandleFunc("POST /api/v1/carts/{cartId}/items", c.AddItem)
	mux.HandleFunc("PATCH /api/v1/carts/{cartId}/items/{cartItemId}", c.UpdateItem)
	mux.HandleFunc("DELETE /api/v1/carts/{cartId}/items/{cartItemId}", c.DeleteItem)

	return mux
}
