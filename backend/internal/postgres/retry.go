package postgres

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

const (
	maxAttempts    = 3
	baseRetryPause = 50 * time.Millisecond
	// Una transferencia puede esperar por su clave de idempotencia y por cada cuenta.
	locksPerAttempt = 3

	deadlockDetected = "40P01"
	lockNotAvailable = "55P03"
)

// Limits reúne los tiempos que deben ser coherentes entre sí.
type Limits struct {
	LockTimeout    time.Duration
	RequestTimeout time.Duration
}

// validate comprueba que el último reintento alcance a terminar antes que la petición.
func (l Limits) validate() error {
	worstCase := maxAttempts * locksPerAttempt * l.LockTimeout
	for attempt := 1; attempt < maxAttempts; attempt++ {
		worstCase += maxRetryPause(attempt)
	}
	if worstCase > l.RequestTimeout {
		return fmt.Errorf("request timeout %s is too short: %d attempts with a lock timeout of %s can take %s",
			l.RequestTimeout, maxAttempts, l.LockTimeout, worstCase)
	}
	return nil
}

func setLockTimeout(tx *gorm.DB, timeout time.Duration) error {
	// El tercer argumento limita el valor a esta transacción: la conexión vuelve limpia al pool.
	value := fmt.Sprintf("%dms", timeout.Milliseconds())
	if err := tx.Exec("SELECT set_config('lock_timeout', ?, true)", value).Error; err != nil {
		return fmt.Errorf("setting lock timeout: %w", err)
	}
	return nil
}

// retryConflicts repite la transacción completa si choca con otra por los bloqueos.
func retryConflicts[T any](ctx context.Context, try func(attempt int) (T, error)) (T, error) {
	var none T
	for attempt := 1; ; attempt++ {
		result, err := try(attempt)
		if !isRetryable(err) {
			return result, err
		}
		if attempt == maxAttempts {
			return none, &domain.RetriesExhaustedError{Attempts: attempt, Err: err}
		}
		if err := pauseBeforeRetry(ctx, attempt); err != nil {
			return none, err
		}
	}
}

// isRetryable reconoce los fallos que se resuelven al repetir la transacción completa.
func isRetryable(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && (pgErr.Code == deadlockDetected || pgErr.Code == lockNotAvailable)
}

func maxRetryPause(attempt int) time.Duration {
	return baseRetryPause << (attempt - 1)
}

// pauseBeforeRetry espera entre la mitad y el total de la pausa. Sin esa variación,
// las transacciones que chocaron volverían a chocar al mismo tiempo.
func pauseBeforeRetry(ctx context.Context, attempt int) error {
	half := maxRetryPause(attempt) / 2
	// #nosec G404 -- solo reparte las esperas, no protege nada.
	timer := time.NewTimer(half + rand.N(half))
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("waiting to retry: %w", ctx.Err())
	}
}
