package port

import (
	"context"

	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/entity"
)

// ============================================================================
// DATA TRANSFER OBJECTS (DTO)
// Input/Output model khusus untuk Use Case (Internal Module)
// ============================================================================

type (

	// CreateProductReq adalah payload untuk membuat produk baru.
	// Menggunakan string untuk Price mencegah floating point error dari input.
	CreateProductReq struct {
		Name  string
		Price string
		Qty   int
	}

	ProductDTO struct {
		ProductId string
		Qty       int
	}

	DispacthProductsReq struct {
		EventID  string
		OrderID  string
		Products []ProductDTO
	}
)

// ============================================================================
// DRIVING PORTS (Primary / Inbound)
// Kontrak yang harus dipanggil oleh Adapter luar (misal: HTTP Handler)
// ============================================================================

type (
	// Service mendefinisikan Use Case yang tersedia di modul Catalog.
	Service interface {
		// CreateProduct mengeksekusi logika bisnis pembuatan produk.
		CreateProduct(ctx context.Context, req CreateProductReq) (*entity.Product, error)

		RestockProduct(ctx context.Context, product_id string, qty int) error

		DispatchProducts(ctx context.Context, req DispacthProductsReq) error
	}
)

// ============================================================================
// DRIVEN PORTS (Secondary / Outbound)
// Kontrak yang harus diimplementasikan oleh Adapter luar (misal: Postgres)
// ============================================================================

type (
	TxManager interface {
		RunInTransaction(ctx context.Context, fn func(ctxTx context.Context) error) error
	}

	// Repository menangani persistensi entitas Product.
	Repository interface {
		Save(ctx context.Context, product *entity.Product) (int, error)
		FindByID(ctx context.Context, id string) (*entity.Product, error)
		FindByIDs(ctx context.Context, ids []string) ([]*entity.Product, error)
		Update(ctx context.Context, product *entity.Product) error
		UpdateMany(ctx context.Context, products []*entity.Product) error
		CheckIfEventAlreadyProcessed(ctx context.Context, eventID string) (bool, error)
		InsertProcessedEvent(ctx context.Context, eventID string) error
	}

	// EventPublisher menangani pengiriman event ke Message Broker atau Outbox.
	EventPublisher interface {
		Publish(ctx context.Context, topic string, event any) error
	}
)
