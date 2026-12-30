package domain

import "time"

// AuditAction identifica la operación auditada.
type AuditAction string

// Operaciones que se auditan.
const (
	ActionCreateAccount  AuditAction = "account.create"
	ActionCreateTransfer AuditAction = "transfer.create"
)

// Tipos de recurso de los eventos.
const (
	ResourceAccount  = "account"
	ResourceTransfer = "transfer"
)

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
	InitialBalanceCents  *int64 `json:"initial_balance_cents,omitempty"`
	SourceAccountID      string `json:"source_account_id,omitempty"`
	DestinationAccountID string `json:"destination_account_id,omitempty"`
	AmountCents          int64  `json:"amount_cents,omitempty"`
	Attempts             int    `json:"attempts,omitempty"`
	IdempotentReplay     bool   `json:"idempotent_replay,omitempty"`
	InvalidField         string `json:"invalid_field,omitempty"`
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
	// AccountID incluye las transferencias donde la cuenta es origen o destino.
	AccountID string
	Result    AuditResult
	RequestID string
	// From se incluye en el rango y To no.
	From time.Time
	To   time.Time
}
