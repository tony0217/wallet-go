package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

var (
	errMalformedJSON          = errors.New("malformed json")
	errIdempotencyKeyRequired = errors.New("idempotency key missing or invalid")
)

const retryAfterSeconds = "1"

// statusClientClosedRequest no es estándar: es la convención de nginx. El cliente ya no
// está para leerlo, pero en los logs distingue un abandono de un fallo del servidor.
const statusClientClosedRequest = 499

// apiError es lo que ve el cliente. La causa solo llega a los logs.
type apiError struct {
	status       int
	code         string
	message      string
	invalidField string
	cause        error
}

func toAPIError(err error) apiError {
	if invalid, ok := errors.AsType[*domain.ValidationError](err); ok {
		return apiError{
			status:       http.StatusUnprocessableEntity,
			code:         "INVALID_DATA",
			message:      invalid.Message,
			invalidField: invalid.Field,
			cause:        err,
		}
	}

	if _, ok := errors.AsType[*domain.RetriesExhaustedError](err); ok || errors.Is(err, context.DeadlineExceeded) {
		return apiError{status: http.StatusServiceUnavailable, code: "TEMPORARILY_UNAVAILABLE", message: "El servicio está ocupado. Intenta de nuevo en un momento", cause: err}
	}

	switch {
	case errors.Is(err, context.Canceled):
		return apiError{status: statusClientClosedRequest, code: "REQUEST_CANCELED", message: "La petición se canceló antes de terminar", cause: err}
	case errors.Is(err, errMalformedJSON):
		return apiError{status: http.StatusBadRequest, code: "MALFORMED_JSON", message: "El cuerpo de la petición no es un JSON válido", cause: err}
	case errors.Is(err, errIdempotencyKeyRequired):
		return apiError{status: http.StatusBadRequest, code: "IDEMPOTENCY_KEY_REQUIRED", message: "Falta la cabecera Idempotency-Key, o no es un UUID", cause: err}
	case errors.Is(err, domain.ErrIdempotencyKeyReused):
		return apiError{status: http.StatusUnprocessableEntity, code: "IDEMPOTENCY_KEY_REUSED", message: "La clave de idempotencia ya se usó con otros datos", cause: err}
	case errors.Is(err, domain.ErrAccountNotFound):
		return apiError{status: http.StatusNotFound, code: "ACCOUNT_NOT_FOUND", message: "La cuenta no existe", cause: err}
	case errors.Is(err, domain.ErrTransferNotFound):
		return apiError{status: http.StatusNotFound, code: "TRANSFER_NOT_FOUND", message: "La transferencia no existe", cause: err}
	case errors.Is(err, domain.ErrInsufficientFunds):
		return apiError{status: http.StatusConflict, code: domain.CodeInsufficientFunds, message: "Saldo insuficiente", cause: err}
	default:
		return internalError(err)
	}
}

func internalError(cause error) apiError {
	return apiError{status: http.StatusInternalServerError, code: "INTERNAL_ERROR", message: "Ocurrió un error inesperado", cause: cause}
}

// isTechnical distingue un fallo técnico de un rechazo por las reglas del negocio.
func (e apiError) isTechnical() bool {
	return e.status >= http.StatusInternalServerError || e.status == statusClientClosedRequest
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (a *api) fail(w http.ResponseWriter, r *http.Request, failure apiError) {
	if failure.status >= http.StatusInternalServerError {
		a.logError(r, "request failed", failure.cause)
	}
	if failure.status == http.StatusServiceUnavailable {
		w.Header().Set("Retry-After", retryAfterSeconds)
	}
	a.writeError(w, r, failure)
}

func (a *api) writeError(w http.ResponseWriter, r *http.Request, failure apiError) {
	a.writeJSON(w, r, failure.status, errorResponse{
		Error: errorDetail{Code: failure.code, Message: failure.message},
	})
}

func (a *api) writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// El estado ya se envió: solo queda registrar el fallo.
	if err := json.NewEncoder(w).Encode(body); err != nil {
		a.logError(r, "response not written", err)
	}
}

func (a *api) logError(r *http.Request, message string, err error) {
	a.Logger.ErrorContext(r.Context(), message,
		"request_id", originFrom(r.Context()).RequestID,
		"error", err)
}
