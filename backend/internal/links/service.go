package links

import (
	"context"
	"errors"

	"github.com/nekogravitycat/linkhub/internal/pkg/password"
)

var (
	ErrSlugTaken     = errors.New("slug already taken")
	ErrRedirectLoop  = errors.New("target url cannot point to the short link domain")
	ErrWrongPassword = errors.New("wrong password")
)

type Service interface {
	// Create adds a link. A non-empty password locks it.
	Create(ctx context.Context, slug, url, password string) error
	Get(ctx context.Context, slug string) (*Link, error)
	List(ctx context.Context, opts ListOptions) ([]*Link, int64, error)
	// Update changes the given fields. For password: nil leaves it unchanged,
	// "" removes the lock, and any other value sets a new password.
	Update(ctx context.Context, slug string, url *string, isActive *bool, password *string) error
	Delete(ctx context.Context, slug string) error
	// Unlock checks password against a locked link and returns the link on
	// success, or ErrWrongPassword (recording the failure) otherwise.
	Unlock(ctx context.Context, slug, password string) (*Link, error)
	// UnlockFailures reports recent wrong-password attempts on slug.
	UnlockFailures(slug string) UnlockFailures
}

type service struct {
	repo           Repository
	redirectDomain string
	failures       *unlockFailureTracker
}

func NewService(repo Repository, redirectDomain string) Service {
	return &service{
		repo:           repo,
		redirectDomain: redirectDomain,
		failures:       newUnlockFailureTracker(),
	}
}

func (s *service) Create(ctx context.Context, slug, url, plainPassword string) error {
	if pointsToRedirectDomain(url, s.redirectDomain) {
		return ErrRedirectLoop
	}

	var hash string
	if plainPassword != "" {
		var err error
		if hash, err = password.Hash(plainPassword); err != nil {
			return err
		}
	}

	// The repository maps the slug UNIQUE-constraint violation to ErrSlugTaken,
	// so no separate existence check is needed (one round-trip instead of two).
	return s.repo.Create(ctx, slug, url, hash)
}

func (s *service) Get(ctx context.Context, slug string) (*Link, error) {
	return s.repo.GetBySlug(ctx, slug)
}

func (s *service) List(ctx context.Context, opts ListOptions) ([]*Link, int64, error) {
	return s.repo.List(ctx, opts)
}

func (s *service) Update(ctx context.Context, slug string, url *string, isActive *bool, plainPassword *string) error {
	link, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return err
	}

	if url != nil {
		if pointsToRedirectDomain(*url, s.redirectDomain) {
			return ErrRedirectLoop
		}
		link.URL = *url
	}
	if isActive != nil {
		link.IsActive = *isActive
	}
	if plainPassword != nil {
		link.PasswordHash = ""
		if *plainPassword != "" {
			if link.PasswordHash, err = password.Hash(*plainPassword); err != nil {
				return err
			}
		}
	}
	// updated_at is maintained by the DB trigger; no need to set it here.

	if err := s.repo.Update(ctx, link); err != nil {
		return err
	}
	if plainPassword != nil {
		// Failures against the old password are no longer meaningful.
		s.failures.reset(slug)
	}
	return nil
}

func (s *service) Delete(ctx context.Context, slug string) error {
	if err := s.repo.Delete(ctx, slug); err != nil {
		return err
	}
	s.failures.reset(slug)
	return nil
}

func (s *service) Unlock(ctx context.Context, slug, plainPassword string) (*Link, error) {
	link, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if !link.IsLocked() {
		return link, nil
	}

	ok, err := password.Verify(plainPassword, link.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !ok {
		s.failures.record(slug)
		return nil, ErrWrongPassword
	}
	return link, nil
}

func (s *service) UnlockFailures(slug string) UnlockFailures {
	return s.failures.get(slug)
}
