package http

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/nekogravitycat/linkhub/internal/pkg/request"
)

type BySlug struct {
	Slug string `uri:"slug" binding:"required"`
}

type CreateLinkRequest struct {
	Slug string `json:"slug" binding:"required"`
	URL  string `json:"url" binding:"required,url"`
	// Password locks the link when non-empty. No length policy is enforced.
	Password string `json:"password"`
}

type UpdateLinkRequest struct {
	URL      *string `json:"url" binding:"omitempty,url"`
	IsActive *bool   `json:"is_active"`
	// Password: omitted leaves the lock unchanged, "" removes it, any other
	// value sets a new password.
	Password *string `json:"password"`
}

type UnlockRequest struct {
	Password string `json:"password"`
}

type UnlockResponse struct {
	URL string `json:"url"`
}

type ListRequest struct {
	request.ListParams
	SortBy   string `form:"sort_by" binding:"omitempty,oneof=created_at updated_at slug id"`
	Keyword  string `form:"keyword"`
	IsActive *bool  `form:"is_active"`
}

type LinkResponse struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	URL      string `json:"url"`
	IsActive bool   `json:"is_active"`
	IsLocked bool   `json:"is_locked"`
	// Wrong-password attempts in roughly the last 24h (in-memory; resets on
	// restart). Only meaningful for locked links.
	FailedUnlocks24h   int        `json:"failed_unlocks_24h"`
	LastFailedUnlockAt *time.Time `json:"last_failed_unlock_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type ListResponse struct {
	Links []*LinkResponse `json:"links"`
	Total int64           `json:"total"`
}

func (r *CreateLinkRequest) Validate() error {
	if r.URL == "" {
		return errors.New("url is required")
	}
	if len(r.URL) > 2048 {
		return errors.New("url is too long (max 2048 chars)")
	}
	if err := ValidateTargetURL(r.URL); err != nil {
		return err
	}
	if r.Slug != "" {
		return ValidateSlug(r.Slug)
	}
	return nil
}

func (r *UpdateLinkRequest) Validate() error {
	if r.URL != nil {
		if *r.URL == "" {
			return errors.New("url cannot be empty")
		}
		if len(*r.URL) > 2048 {
			return errors.New("url is too long (max 2048 chars)")
		}
		if err := ValidateTargetURL(*r.URL); err != nil {
			return err
		}
	}
	return nil
}

func (r *ListRequest) Validate() error {
	// Sanitization: Trim whitespace
	r.Keyword = strings.TrimSpace(r.Keyword)

	// Sanitization: Remove non-printable ASCII characters (0-31)
	r.Keyword = strings.Map(func(r rune) rune {
		if r < 32 {
			return -1
		}
		return r
	}, r.Keyword)

	if r.Keyword != "" {
		if len(r.Keyword) < 3 {
			return errors.New("keyword must be at least 3 characters long")
		}
		if len(r.Keyword) > 64 {
			return errors.New("keyword is too long (max 64 chars)")
		}
	}
	return nil
}

// ValidateTargetURL only allows absolute http(s) URLs with a host. The
// binding's "url" rule alone accepts any scheme, including javascript: and
// data:, which the unlock page would run in the redirect domain's origin.
func ValidateTargetURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("url is invalid")
	}
	if scheme := strings.ToLower(u.Scheme); scheme != "http" && scheme != "https" {
		return errors.New("url must start with http:// or https://")
	}
	if u.Host == "" {
		return errors.New("url must include a host")
	}
	return nil
}

var slugRegex = regexp.MustCompile(`^[a-zA-Z0-9-_]+$`)

func ValidateSlug(slug string) error {
	if slug == "" {
		return errors.New("slug is required")
	}
	if len(slug) > 32 {
		return errors.New("slug is too long (max 32 chars)")
	}
	if !slugRegex.MatchString(slug) {
		return errors.New("slug contains invalid characters")
	}
	return nil
}
