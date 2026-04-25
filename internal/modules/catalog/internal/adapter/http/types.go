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
	createProductRequest struct {
		Name  string `json:"name"  validate:"required"`
		Price string `json:"price" validate:"required"`
		Qty   int    `json:"qty"   validate:"gte=0"`
	}

	restockProductRequest struct {
		Qty int `json:"qty" validate:"required,gt=0"`
	}
)

type (
	createProductResponse struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Price    string `json:"price"`
		Quantity int    `json:"quantity"`
	}

	restockProductResponse struct {
		Message   string `json:"message"`
		ProductID string `json:"product_id"`
		NewQty    int    `json:"new_qty"`
	}
)
