package service

import (
	"context"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

const recordFailureTimeout = 2 * time.Second

type auditStore interface {
	SaveAuditRecord(ctx context.Context, record domain.AuditRecord) error
	AuditEvents(ctx context.Context, filter domain.AuditFilter, page domain.PageRequest) (domain.Page[domain.AuditEvent], error)
}

// Audit registra las operaciones fallidas y consulta la auditoría.
type Audit struct {
	store auditStore
}

// NewAudit crea el servicio de auditoría.
func NewAudit(store auditStore) *Audit {
	return &Audit{store: store}
}

// RecordFailure guarda un evento fuera de la transacción que falló.
func (s *Audit) RecordFailure(ctx context.Context, record domain.AuditRecord) error {
	// La petición puede estar cancelada o sin tiempo, y justo ese caso hay que auditarlo.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordFailureTimeout)
	defer cancel()

	return s.store.SaveAuditRecord(ctx, record)
}

// Events devuelve los eventos que cumplen el filtro, del más nuevo al más viejo.
func (s *Audit) Events(ctx context.Context, filter domain.AuditFilter, page domain.PageRequest) (domain.Page[domain.AuditEvent], error) {
	return s.store.AuditEvents(ctx, filter, page)
}
