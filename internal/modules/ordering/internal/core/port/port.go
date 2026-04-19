package port

import (
	"context"

	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/entity"
)

type TxManager interface {
	RunInTransaction(ctx context.Context, fn func(ctxTx context.Context) error) error
}

type Repository interface {
	Save(ctx context.Context, order *entity.Order) (string, error)
	FindByID(ctx context.Context, id string) (*entity.Order, error)
	Update(ctx context.Context, order *entity.Order) error
}

type Service interface {
	CreateOrder(ctx context.Context) (*entity.Order, error)
}

type EventPublisher interface {
	Publish(ctx context.Context, topic string, id string, payload any) error
}
