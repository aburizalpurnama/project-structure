package http

import (
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/port"
)

type Handler struct {
	svc port.Service // Calling Driving Port
}

func NewHandler(svc port.Service) *Handler {
	return &Handler{svc: svc}
}
