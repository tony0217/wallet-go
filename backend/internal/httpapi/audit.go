package httpapi

import (
	"net/http"
	"time"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

type auditEventResponse struct {
	ID           int64                `json:"id"`
	CreatedAt    time.Time            `json:"created_at"`
	RequestID    string               `json:"request_id"`
	SessionID    *string              `json:"session_id"`
	Action       domain.AuditAction   `json:"action"`
	ResourceType string               `json:"resource_type"`
	ResourceID   *string              `json:"resource_id"`
	Result       domain.AuditResult   `json:"result"`
	ErrorCode    *string              `json:"error_code"`
	DurationMS   int64                `json:"duration_ms"`
	Metadata     domain.AuditMetadata `json:"metadata"`
}

type auditEventsResponse struct {
	AuditEvents []auditEventResponse `json:"audit_events"`
	NextCursor  *int64               `json:"next_cursor"`
}

// recordFailure audita una operación que no cambió nada. Si no puede, la respuesta sigue igual.
func (a *api) recordFailure(r *http.Request, action domain.AuditAction, resourceType string, metadata domain.AuditMetadata, failure apiError) {
	metadata.InvalidField = failure.invalidField

	result := domain.ResultRejected
	if failure.status >= http.StatusInternalServerError {
		result = domain.ResultError
	}

	err := a.Audit.RecordFailure(r.Context(), domain.AuditRecord{
		Origin:       originFrom(r.Context()),
		Action:       action,
		ResourceType: resourceType,
		Result:       result,
		ErrorCode:    failure.code,
		Metadata:     metadata,
	})
	if err != nil {
		a.logError(r, "audit event not recorded", err)
	}
}

func (a *api) listAuditEvents(w http.ResponseWriter, r *http.Request) {
	filter, err := parseAuditFilter(r.URL.Query())
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}
	pageRequest, err := parsePage(r.URL.Query())
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}

	page, err := a.Audit.Events(r.Context(), filter, pageRequest)
	if err != nil {
		a.fail(w, r, toAPIError(err))
		return
	}

	response := auditEventsResponse{
		AuditEvents: make([]auditEventResponse, 0, len(page.Items)),
		NextCursor:  nullIfZero(page.NextCursor),
	}
	for _, event := range page.Items {
		response.AuditEvents = append(response.AuditEvents, auditEventResponse{
			ID:           event.ID,
			CreatedAt:    event.CreatedAt,
			RequestID:    event.RequestID,
			SessionID:    nullIfZero(event.SessionID),
			Action:       event.Action,
			ResourceType: event.ResourceType,
			ResourceID:   nullIfZero(event.ResourceID),
			Result:       event.Result,
			ErrorCode:    nullIfZero(event.ErrorCode),
			DurationMS:   event.DurationMS,
			Metadata:     event.Metadata,
		})
	}
	a.writeJSON(w, r, http.StatusOK, response)
}

func nullIfZero[T comparable](value T) *T {
	var zero T
	if value == zero {
		return nil
	}
	return &value
}
