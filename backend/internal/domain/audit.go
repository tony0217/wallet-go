package domain

import "time"

// AuditAction identifica la operación auditada.
type AuditAction string

// ActionCreateAccount es la creación de una cuenta.
const ActionCreateAccount AuditAction = "account.create"

// ResourceAccount es el tipo de recurso de las cuentas.
const ResourceAccount = "account"

// AuditResult resume cómo terminó una operación.
type AuditResult string

// Resultados posibles de una operación auditada.
const (
	ResultSuccess  AuditResult = "success"
	ResultRejected AuditResult = "rejected"
	ResultError    AuditResult = "error"
)

// AuditMetadata es la lista cerrada de datos adicionales que se pueden auditar.
type AuditMetadata struct {
	InitialBalanceCents *int64 `json:"initial_balance_cents,omitempty"`
	InvalidField        string `json:"invalid_field,omitempty"`
}

// Origin identifica la petición que inició una operación.
type Origin struct {
	RequestID string
	// SessionID es anónimo y lo elige el cliente: no prueba quién es la persona.
	SessionID string
	StartedAt time.Time
}

// AuditRecord es un evento por guardar. Los textos vacíos se guardan como nulos.
type AuditRecord struct {
	Origin       Origin
	Action       AuditAction
	ResourceType string
	ResourceID   string
	Result       AuditResult
	ErrorCode    string
	Metadata     AuditMetadata
}

// AuditEvent es un evento ya guardado.
type AuditEvent struct {
	ID           int64
	CreatedAt    time.Time
	RequestID    string
	SessionID    string
	Action       AuditAction
	ResourceType string
	ResourceID   string
	Result       AuditResult
	ErrorCode    string
	DurationMS   int64
	Metadata     AuditMetadata
}

// AuditFilter limita la consulta de eventos. Los campos vacíos no filtran.
type AuditFilter struct {
	AccountID string
	Result    AuditResult
	RequestID string
	// From se incluye en el rango y To no.
	From time.Time
	To   time.Time
}
