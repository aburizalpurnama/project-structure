package inmemory

import (
	"context"
	"encoding/json"
	"log"

	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/port"
)

type handler struct {
	repo port.Repository
	svc  port.Service
}

func NewHandler(svc port.Service) *handler {
	return &handler{
		svc: svc,
	}
}

func (h *handler) HandleOrderCreated(ctx context.Context, id string, rawPayload []byte) error {
	alreadyProcessed, err := h.repo.CheckIfEventAlreadyProcessed(ctx, id)
	if err != nil {
		return err
	}

	if alreadyProcessed {
		return nil
	}

	// parsing payload
	var payload struct {
		OrderId  string `json:"order_id"`
		Products []struct {
			ProductID string `json:"product_id"`
			Qty       int    `json:"qty"`
		}
	}

	if err := json.Unmarshal(rawPayload, &payload); err != nil {
		log.Printf("Gagal unmarshal payload dari message %s: %v", id, err)

		// Jika format JSON rusak, biasanya kita return nil agar di-Ack (dibuang),
		// karena di-retry (Nack) berkali-kali pun akan tetap error (Unrecoverable Error).
		// Di sistem enterprise, ini biasanya dimasukkan ke Dead Letter Queue (DLQ).
		return nil
	}

	products := make([]port.ProductDTO, len(payload.Products))
	for i, p := range payload.Products {
		products[i].ProductId = p.ProductID
		products[i].Qty = p.Qty
	}

	req := port.DispacthProductsReq{
		EventID:  id,
		OrderID:  payload.OrderId,
		Products: products,
	}

	if err := h.svc.DispatchProducts(ctx, req); err != nil {
		return err
	}

	return nil
}
