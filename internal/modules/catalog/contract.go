package catalog

import (
	"context"

	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/port"
)

// CatalogAPI is the public contract exposed by the Catalog module to other
// modules and to the server's dependency injection layer.
type CatalogAPI interface {
	CreateProduct(ctx context.Context, req port.CreateProductReq) (*port.ProductDTO, error)
	RestockProduct(ctx context.Context, productID string, qty int) error
	DispatchProducts(ctx context.Context, req port.DispatchProductsReq) error
}
