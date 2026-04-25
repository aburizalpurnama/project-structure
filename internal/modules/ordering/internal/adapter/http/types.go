package http

// ============================================================================
// REQUEST / RESPONSE TYPES
// ============================================================================
// These types are used exclusively by the HTTP handler methods for
// JSON serialisation/deserialisation. They are kept separate from the
// handler logic to keep handler.go focused on request processing.
//
// Validation is performed using struct tags recognised by the
// go-playground/validator library. The validator instance is created
// once in handler.go and reused across all requests.
// ============================================================================

type (
	addItemRequest struct {
		ProductID string `json:"product_id" validate:"required,uuid_rfc4122"`
		Quantity  int    `json:"quantity"    validate:"required,gt=0"`
		Price     string `json:"price"       validate:"required"`
	}

	payOrderRequest struct {
		Amount string `json:"amount" validate:"required"`
	}
)

type (
	createOrderResponse struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}

	addItemResponse struct {
		Message string `json:"message"`
		OrderID string `json:"order_id"`
	}

	payOrderResponse struct {
		Message string `json:"message"`
		OrderID string `json:"order_id"`
		Status  string `json:"status"`
	}
)
