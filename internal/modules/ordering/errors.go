package ordering

import (
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/entity"
)

// ALIASING: Ekspos error internal ke publik
var (
	ErrInsufficientPayment = entity.ErrInsufficientPayment
	ErrItemNotFound        = entity.ErrItemNotFound
)
