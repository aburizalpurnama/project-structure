package http

import (
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts all ordering HTTP routes onto the given chi router.
//
// Route Table:
//
//	POST /api/v1/orders                — HandleCreateOrder (create a new empty order)
//	POST /api/v1/orders/{orderID}/items — HandleAddItem     (add a line item to an order)
//	POST /api/v1/orders/{orderID}/pay    — HandlePayOrder    (process payment for an order)
func RegisterRoutes(mux *chi.Mux, handler *Handler) {
	mux.Route("/api/v1/orders", func(r chi.Router) {
		r.Post("/", handler.HandleCreateOrder)
		r.Post("/{orderID}/items", handler.HandleAddItem)
		r.Post("/{orderID}/pay", handler.HandlePayOrder)
	})
}
