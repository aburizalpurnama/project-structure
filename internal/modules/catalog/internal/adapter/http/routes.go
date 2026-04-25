package http

import (
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts all catalog HTTP routes onto the given chi router.
//
// Route Table:
//
//	POST /api/v1/products                     — HandleCreateProduct  (create a new product)
//	POST /api/v1/products/{productID}/restock — HandleRestockProduct (restock a product)
func RegisterRoutes(mux *chi.Mux, handler *Handler) {
	mux.Route("/api/v1/products", func(r chi.Router) {
		r.Post("/", handler.HandleCreateProduct)
		r.Post("/{productID}/restock", handler.HandleRestockProduct)
	})
}
