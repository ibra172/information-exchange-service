package threat

import "time"

// Threat содержит сведения об угрозе, связанной с файлом.
type Threat struct {
	MD5         string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
