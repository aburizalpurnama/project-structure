package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"

	infrahttp "github.com/aburizalpurnama/project-structure/internal/infrastructure/http"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/entity"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/port"
	"github.com/shopspring/decimal"
)

// ============================================================================
// DRIVING ADAPTER — HTTP Handler
// ============================================================================
// Handler is the HTTP driving adapter (primary adapter) that translates
// incoming HTTP requests into calls against the Service port (hexagonal
// architecture). It is responsible for:
//   - Parsing request bodies and query parameters
//   - Calling the appropriate service method
//   - Marshalling responses back to JSON using the standard API envelope
//   - Translating domain errors into appropriate HTTP status codes
//
// The Handler also implements the public ordering.API interface (defined in
// the module root contract.go) so that other modules can call ordering
// operations programmatically without going through HTTP.
// ============================================================================

// Handler implements the HTTP transport layer for the Ordering module.
type Handler struct {
	svc port.Service // Driving Port
	validator *validator.Validate
}

// NewHandler creates a new HTTP handler with the injected service.
func NewHandler(svc port.Service) *Handler {
	return &Handler{
		svc: svc,
		validator: validator.New(),
	}
}

// ============================================================================
// PUBLIC API METHODS (satisfies ordering.API via duck typing)
// ============================================================================

// CreateOrder creates a new empty order and returns its public DTO.
// This method satisfies the ordering.API interface.
func (h *Handler) CreateOrder(ctx context.Context) (*entity.Order, error) {
	return h.svc.CreateOrder(ctx)
}

// AddItem adds a line item to an existing order.
// This method satisfies the ordering.API interface.
func (h *Handler) AddItem(ctx context.Context, orderID, productID string, qty int, price decimal.Decimal) error {
	return h.svc.AddItemToOrder(ctx, orderID, productID, qty, price)
}

// PayOrder processes payment for an order.
// This method satisfies the ordering.API interface.
func (h *Handler) PayOrder(ctx context.Context, orderID string, amount decimal.Decimal) error {
	return h.svc.PayOrder(ctx, orderID, amount)
}

// ============================================================================
// HTTP HANDLER METHODS
// ============================================================================

// HandleCreateOrder handles POST /api/v1/orders
// It creates a new empty order with PENDING status.
func (h *Handler) HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	order, err := h.CreateOrder(r.Context())
	if err != nil {
		infrahttp.WriteInternalError(w, "failed to create order", err)
		return
	}

	resp := createOrderResponse{
		ID:     order.ID,
		Status: string(order.Status),
	}

	infrahttp.WriteSuccess(w, http.StatusCreated, resp, "order created successfully")
}

// HandleAddItem handles POST /api/v1/orders/{orderID}/items
// It adds a new line item to an existing order.
func (h *Handler) HandleAddItem(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("orderID")
	if orderID == "" {
		infrahttp.WriteError(w, http.StatusBadRequest, "MISSING_ORDER_ID", "order ID is required", nil)
		return
	}

	var req addItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		infrahttp.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "invalid request body", err)
		return
	}

	if err := h.validator.Struct(req); err != nil {
		infrahttp.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", formatValidationErrors(err), nil)
		return
	}

	price, err := decimal.NewFromString(req.Price)
	if err != nil {
		infrahttp.WriteError(w, http.StatusBadRequest, "INVALID_PRICE", "price must be a valid decimal number", err)
		return
	}

	if err := h.AddItem(r.Context(), orderID, req.ProductID, req.Quantity, price); err != nil {
		if errors.Is(err, entity.ErrItemNotFound) {
			infrahttp.WriteNotFound(w, "order", err)
			return
		}
		infrahttp.WriteInternalError(w, "failed to add item to order", err)
		return
	}

	resp := addItemResponse{
		Message: "item added successfully",
		OrderID: orderID,
	}

	infrahttp.WriteSuccess(w, http.StatusOK, resp)
}

// HandlePayOrder handles POST /api/v1/orders/{orderID}/pay
// It processes payment against the order total.
func (h *Handler) HandlePayOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("orderID")
	if orderID == "" {
		infrahttp.WriteError(w, http.StatusBadRequest, "MISSING_ORDER_ID", "order ID is required", nil)
		return
	}

	var req payOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		infrahttp.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "invalid request body", err)
		return
	}

	if err := h.validator.Struct(req); err != nil {
		infrahttp.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", formatValidationErrors(err), nil)
		return
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		infrahttp.WriteError(w, http.StatusBadRequest, "INVALID_AMOUNT", "amount must be a valid decimal number", err)
		return
	}

	if err := h.PayOrder(r.Context(), orderID, amount); err != nil {
		if errors.Is(err, entity.ErrInsufficientPayment) {
			infrahttp.WriteValidationError(w, "insufficient payment amount", err)
			return
		}
		if errors.Is(err, entity.ErrItemNotFound) {
			infrahttp.WriteNotFound(w, "order", err)
			return
		}
		infrahttp.WriteInternalError(w, "failed to process payment", err)
		return
	}

	resp := payOrderResponse{
		Message: "payment processed successfully",
		OrderID: orderID,
		Status:  string(entity.OrderStatusPaid),
	}

	infrahttp.WriteSuccess(w, http.StatusOK, resp)
}

// ============================================================================
// HELPERS
// ============================================================================

// formatValidationErrors converts validator.ValidationErrors into a
// human-readable string summarising all failed field constraints.
func formatValidationErrors(err error) string {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		msg := ""
		for i, fe := range ve {
			if i > 0 {
				msg += "; "
			}
			msg += fe.Field() + " failed on '" + fe.Tag() + "'"
		}
		return msg
	}
	return err.Error()
}
