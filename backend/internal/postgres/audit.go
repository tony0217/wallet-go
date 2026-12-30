package postgres

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type auditEventRow struct {
	ID           int64     `gorm:"primaryKey"`
	CreatedAt    time.Time `gorm:"autoCreateTime:false;default:clock_timestamp()"`
	RequestID    string
	SessionID    *string
	Action       domain.AuditAction
	ResourceType string
	ResourceID   *string
	Result       domain.AuditResult
	ErrorCode    *string
	DurationMS   int64                `gorm:"column:duration_ms"`
	Metadata     domain.AuditMetadata `gorm:"serializer:json"`
}

func (auditEventRow) TableName() string { return "audit_events" }

func (r auditEventRow) toDomain() domain.AuditEvent {
	return domain.AuditEvent{
		ID:           r.ID,
		CreatedAt:    r.CreatedAt.UTC(),
		RequestID:    r.RequestID,
		SessionID:    emptyIfNull(r.SessionID),
		Action:       r.Action,
		ResourceType: r.ResourceType,
		ResourceID:   emptyIfNull(r.ResourceID),
		Result:       r.Result,
		ErrorCode:    emptyIfNull(r.ErrorCode),
		DurationMS:   r.DurationMS,
		Metadata:     r.Metadata,
	}
}

// SaveAuditRecord guarda un evento por sí solo, fuera de cualquier otra transacción.
func (s *Store) SaveAuditRecord(ctx context.Context, record domain.AuditRecord) error {
	return insertAuditRecord(s.db.WithContext(ctx), record)
}

// insertAuditRecord recibe la conexión para poder participar en la transacción de quien llama.
func insertAuditRecord(db *gorm.DB, record domain.AuditRecord) error {
	row := auditEventRow{
		RequestID:    record.Origin.RequestID,
		SessionID:    nullIfEmpty(record.Origin.SessionID),
		Action:       record.Action,
		ResourceType: record.ResourceType,
		ResourceID:   nullIfEmpty(record.ResourceID),
		Result:       record.Result,
		ErrorCode:    nullIfEmpty(record.ErrorCode),
		DurationMS:   time.Since(record.Origin.StartedAt).Milliseconds(),
		Metadata:     record.Metadata,
	}
	if err := db.Create(&row).Error; err != nil {
		return fmt.Errorf("inserting audit event: %w", err)
	}
	return nil
}

// AuditEvents devuelve una página de los eventos que cumplen el filtro.
func (s *Store) AuditEvents(ctx context.Context, filter domain.AuditFilter, page domain.PageRequest) (domain.Page[domain.AuditEvent], error) {
	query := s.db.WithContext(ctx)
	if filter.AccountID != "" {
		query = query.Where(`(resource_type = ? AND resource_id = ?)
			OR metadata->>'source_account_id' = ? OR metadata->>'destination_account_id' = ?`,
			domain.ResourceAccount, filter.AccountID, filter.AccountID, filter.AccountID)
	}
	if filter.Result != "" {
		query = query.Where("result = ?", filter.Result)
	}
	if filter.RequestID != "" {
		query = query.Where("request_id = ?", filter.RequestID)
	}
	if !filter.From.IsZero() {
		query = query.Where("created_at >= ?", filter.From)
	}
	if !filter.To.IsZero() {
		query = query.Where("created_at < ?", filter.To)
	}

	var rows []auditEventRow
	if err := newestFirst(query, page).Find(&rows).Error; err != nil {
		return domain.Page[domain.AuditEvent]{}, fmt.Errorf("querying audit events: %w", err)
	}
	return toPage(rows, page.Limit, auditEventRow.toDomain, func(r auditEventRow) int64 { return r.ID }), nil
}

func nullIfEmpty(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func emptyIfNull(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
