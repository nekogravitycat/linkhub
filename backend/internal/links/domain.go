package links

import (
	"time"

	"github.com/nekogravitycat/linkhub/internal/pkg/request"
)

type Link struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	URL      string `json:"url"`
	IsActive bool   `json:"is_active"`
	// PasswordHash is the Argon2id hash of the unlock password, or "" when the
	// link is not locked. Never serialized: API responses expose IsLocked only.
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ListOptions struct {
	request.ListParams
	SortBy   string
	Keyword  string
	IsActive *bool
}

// IsLocked reports whether visitors must enter a password to be redirected.
func (l *Link) IsLocked() bool {
	return l.PasswordHash != ""
}
