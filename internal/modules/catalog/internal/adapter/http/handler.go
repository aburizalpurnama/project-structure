package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"

	infrahttp "github.com/aburizalpurnama/project-structure/internal/infrastructure/http"
	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/entity"
	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/port"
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
// The Handler also implements the public catalog.CatalogAPI interface (defined
// in the module root contract.go) so that other modules can call catalog
// operations programmatically without going through HTTP.
// ============================================================================

// Handler implements the HTTP transport layer for the Catalog module.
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
// PUBLIC API METHODS (satisfies catalog.CatalogAPI via duck typing)
// ============================================================================

// CreateProduct creates a new product and returns its public DTO.
// This method satisfies the catalog.CatalogAPI interface.
func (h *Handler) CreateProduct(ctx context.Context, req port.CreateProductReq) (*port.ProductDTO, error) {
	product, err := h.svc.CreateProduct(ctx, req)
	if err != nil {
		return nil, err
	}

	return &port.ProductDTO{
		ID:       product.ID,
		Name:     product.Name,
		Price:    product.Price.String(),
		Quantity: product.Qty,
	}, nil
}

// RestockProduct adds stock to an existing product.
// This method satisfies the catalog.CatalogAPI interface.
func (h *Handler) RestockProduct(ctx context.Context, productID string, qty int) error {
	return h.svc.RestockProduct(ctx, port.RestockProductReq{
		ProductID: productID,
		Qty:       qty,
	})
}

// DispatchProducts dispatches products for an order (event-driven).
// This method satisfies the catalog.CatalogAPI interface.
func (h *Handler) DispatchProducts(ctx context.Context, req port.DispatchProductsReq) error {
	return h.svc.DispatchProducts(ctx, req)
}

// ============================================================================
// HTTP HANDLER METHODS
// ============================================================================

// HandleCreateProduct handles POST /api/v1/products
// It creates a new product with the given name, price, and initial quantity.
func (h *Handler) HandleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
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

	product, err := h.svc.CreateProduct(r.Context(), port.CreateProductReq{
		Name:  req.Name,
		Price: req.Price,
		Qty:   req.Qty,
	})
	if err != nil {
		if errors.Is(err, entity.ErrEmptyProductName) || errors.Is(err, entity.ErrInvalidPrice) || errors.Is(err, entity.ErrInvalidQuantity) {
			infrahttp.WriteValidationError(w, err.Error(), err)
			return
		}
		infrahttp.WriteInternalError(w, "failed to create product", err)
		return
	}

	resp := createProductResponse{
		ID:       product.ID,
		Name:     product.Name,
		Price:    price.String(),
		Quantity: product.Qty,
	}

	infrahttp.WriteSuccess(w, http.StatusCreated, resp, "product created successfully")
}

// HandleRestockProduct handles POST /api/v1/products/{productID}/restock
// It adds stock to an existing product.
func (h *Handler) HandleRestockProduct(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("productID")
	if productID == "" {
		infrahttp.WriteError(w, http.StatusBadRequest, "MISSING_PRODUCT_ID", "product ID is required", nil)
		return
	}

	var req restockProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		infrahttp.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "invalid request body", err)
		return
	}

	if err := h.validator.Struct(req); err != nil {
		infrahttp.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", formatValidationErrors(err), nil)
		return
	}

	if err := h.svc.RestockProduct(r.Context(), port.RestockProductReq{
		ProductID: productID,
		Qty:       req.Qty,
	}); err != nil {
		if errors.Is(err, entity.ErrInvalidQuantity) {
			infrahttp.WriteValidationError(w, err.Error(), err)
			return
		}
		infrahttp.WriteInternalError(w, "failed to restock product", err)
		return
	}

	resp := restockProductResponse{
		Message:   "product restocked successfully",
		ProductID: productID,
		NewQty:    req.Qty,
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
