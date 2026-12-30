package postgres

import (
	"database/sql"
	"fmt"
	"time"

	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/tony0217/wallet-go/backend/internal/domain"
)

// Store guarda y consulta los datos de la billetera.
type Store struct {
	db          *gorm.DB
	lockTimeout time.Duration
}

// NewStore usa GORM sobre un pool ya abierto. Rechaza límites con los que no cabrían los reintentos.
func NewStore(pool *sql.DB, limits Limits) (*Store, error) {
	if err := limits.validate(); err != nil {
		return nil, err
	}

	db, err := gorm.Open(gormpostgres.New(gormpostgres.Config{Conn: pool}), &gorm.Config{
		// El logger de GORM escribe el SQL con sus valores. Los errores ya se devuelven a quien llama.
		Logger: logger.Discard,
		// La API arranca aunque la base no responda todavía: /healthz informa su estado.
		DisableAutomaticPing: true,
	})
	if err != nil {
		return nil, fmt.Errorf("opening gorm: %w", err)
	}
	return &Store{db: db, lockTimeout: limits.LockTimeout}, nil
}

// newestFirst pide una fila de más para saber si existe otra página.
func newestFirst(query *gorm.DB, page domain.PageRequest) *gorm.DB {
	if page.Cursor > 0 {
		query = query.Where("id < ?", page.Cursor)
	}
	return query.Order("id DESC").Limit(page.Limit + 1)
}

func toPage[Row, Item any](rows []Row, limit int, toItem func(Row) Item, id func(Row) int64) domain.Page[Item] {
	var page domain.Page[Item]
	if len(rows) > limit {
		rows = rows[:limit]
		page.NextCursor = id(rows[limit-1])
	}
	page.Items = make([]Item, 0, len(rows))
	for _, row := range rows {
		page.Items = append(page.Items, toItem(row))
	}
	return page
}
