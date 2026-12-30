package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"uuid"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

const (
	maxBodyBytes     = 64 * 1024
	defaultPageLimit = 20
	maxPageLimit     = 100
)

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	err := decoder.Decode(target)
	if wrongType, ok := errors.AsType[*json.UnmarshalTypeError](err); ok && wrongType.Field != "" {
		return &domain.ValidationError{Field: wrongType.Field, Message: "El campo " + wrongType.Field + " tiene un valor no válido"}
	}
	if err != nil {
		return fmt.Errorf("%w: %w", errMalformedJSON, err)
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: unexpected data after the first value", errMalformedJSON)
	}
	return nil
}

func parseUUID(field, value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return "", &domain.ValidationError{Field: field, Message: "El campo " + field + " debe ser un UUID"}
	}
	return id.String(), nil
}

func parsePage(query url.Values) (domain.PageRequest, error) {
	page := domain.PageRequest{Limit: defaultPageLimit}

	if value := query.Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 || limit > maxPageLimit {
			return domain.PageRequest{}, &domain.ValidationError{Field: "limit", Message: "El límite debe estar entre 1 y 100"}
		}
		page.Limit = limit
	}
	if value := query.Get("cursor"); value != "" {
		cursor, err := strconv.ParseInt(value, 10, 64)
		if err != nil || cursor < 1 {
			return domain.PageRequest{}, &domain.ValidationError{Field: "cursor", Message: "El cursor no es válido"}
		}
		page.Cursor = cursor
	}
	return page, nil
}

func parseAuditFilter(query url.Values) (domain.AuditFilter, error) {
	var filter domain.AuditFilter
	var err error

	if value := query.Get("account_id"); value != "" {
		if filter.AccountID, err = parseUUID("account_id", value); err != nil {
			return domain.AuditFilter{}, err
		}
	}
	if value := query.Get("request_id"); value != "" {
		if filter.RequestID, err = parseUUID("request_id", value); err != nil {
			return domain.AuditFilter{}, err
		}
	}
	if filter.Result, err = parseResult(query.Get("result")); err != nil {
		return domain.AuditFilter{}, err
	}
	if filter.From, err = parseTime("from", query.Get("from")); err != nil {
		return domain.AuditFilter{}, err
	}
	if filter.To, err = parseTime("to", query.Get("to")); err != nil {
		return domain.AuditFilter{}, err
	}
	return filter, nil
}

func parseResult(value string) (domain.AuditResult, error) {
	switch result := domain.AuditResult(value); result {
	case "", domain.ResultSuccess, domain.ResultRejected, domain.ResultError:
		return result, nil
	default:
		return "", &domain.ValidationError{Field: "result", Message: "El resultado debe ser success, rejected o error"}
	}
}

func parseTime(field, value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, &domain.ValidationError{Field: field, Message: "El campo " + field + " debe ser una fecha como 2026-01-31T00:00:00Z"}
	}
	return parsed, nil
}

// readIdempotencyKey devuelve la clave normalizada que identifica la operación del cliente.
func readIdempotencyKey(r *http.Request) (string, error) {
	key, err := uuid.Parse(r.Header.Get("Idempotency-Key"))
	if err != nil {
		return "", errIdempotencyKeyRequired
	}
	return key.String(), nil
}
