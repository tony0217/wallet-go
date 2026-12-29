package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

var errMalformedJSON = errors.New("malformed json")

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

	switch {
	case errors.Is(err, errMalformedJSON):
		return apiError{status: http.StatusBadRequest, code: "MALFORMED_JSON", message: "El cuerpo de la petición no es un JSON válido", cause: err}
	case errors.Is(err, domain.ErrAccountNotFound):
		return apiError{status: http.StatusNotFound, code: "ACCOUNT_NOT_FOUND", message: "La cuenta no existe", cause: err}
	default:
		return apiError{status: http.StatusInternalServerError, code: "INTERNAL_ERROR", message: "Ocurrió un error inesperado", cause: err}
	}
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
