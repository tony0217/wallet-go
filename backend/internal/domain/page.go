package domain

// PageRequest pide una página de resultados, del más nuevo al más viejo.
type PageRequest struct {
	// Cursor es el ID del último resultado recibido. Cero pide la primera página.
	Cursor int64
	Limit  int
}

// Page es una página de resultados. NextCursor vale cero en la última.
type Page[T any] struct {
	Items      []T
	NextCursor int64
}
