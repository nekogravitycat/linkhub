package links

import (
	"context"
	"errors"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pgUniqueViolation is the PostgreSQL SQLSTATE code for a unique_violation.
const pgUniqueViolation = "23505"

var (
	ErrLinkNotFound = errors.New("link not found")
)

type Repository interface {
	Create(ctx context.Context, slug, url, passwordHash string) error
	GetBySlug(ctx context.Context, slug string) (*Link, error)
	Update(ctx context.Context, link *Link) error
	Delete(ctx context.Context, slug string) error
	List(ctx context.Context, opts ListOptions) ([]*Link, int64, error)
}

type repository struct {
	db *pgxpool.Pool
	sb sq.StatementBuilderType
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{
		db: db,
		sb: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

func (r *repository) Create(ctx context.Context, slug, url, passwordHash string) error {
	query := r.sb.Insert("links").
		Columns("slug", "url", "password_hash").
		Values(slug, url, nullIfEmpty(passwordHash))

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx, sqlStr, args...)
	if err != nil {
		// Rely on the slug UNIQUE constraint instead of a pre-INSERT existence
		// check, so creation is a single round-trip.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return ErrSlugTaken
		}
		return err
	}

	return nil
}

func (r *repository) GetBySlug(ctx context.Context, slug string) (*Link, error) {
	query := r.sb.Select("id", "slug", "url", "is_active", "COALESCE(password_hash, '')", "created_at", "updated_at").
		From("links").
		Where(sq.Eq{"slug": slug})

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	var link Link

	err = r.db.QueryRow(ctx, sqlStr, args...).Scan(
		&link.ID,
		&link.Slug,
		&link.URL,
		&link.IsActive,
		&link.PasswordHash,
		&link.CreatedAt,
		&link.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLinkNotFound
		}
		return nil, err
	}

	return &link, nil
}

func (r *repository) Update(ctx context.Context, link *Link) error {
	// updated_at is maintained by the update_links_updated_at trigger.
	query := r.sb.Update("links").
		Set("url", link.URL).
		Set("is_active", link.IsActive).
		Set("password_hash", nullIfEmpty(link.PasswordHash)).
		Where(sq.Eq{"slug": link.Slug})

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return err
	}

	result, err := r.db.Exec(ctx, sqlStr, args...)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrLinkNotFound
	}

	return nil
}

// nullIfEmpty maps "" to SQL NULL so an unlocked link stores no hash at all.
func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (r *repository) Delete(ctx context.Context, slug string) error {
	query := r.sb.Delete("links").
		Where(sq.Eq{"slug": slug})

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return err
	}

	result, err := r.db.Exec(ctx, sqlStr, args...)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrLinkNotFound
	}

	return nil
}

func (r *repository) List(ctx context.Context, opts ListOptions) ([]*Link, int64, error) {
	baseQuery := r.sb.Select("id", "slug", "url", "is_active", "COALESCE(password_hash, '')", "created_at", "updated_at").
		From("links")

	if opts.IsActive != nil {
		baseQuery = baseQuery.Where(sq.Eq{"is_active": *opts.IsActive})
	}

	if opts.Keyword != "" {
		// Escape special characters for ILIKE
		escaper := strings.NewReplacer(
			`\`, `\\`,
			`%`, `\%`,
			`_`, `\_`,
		)
		cleanKeyword := escaper.Replace(opts.Keyword)
		pattern := "%" + cleanKeyword + "%"
		baseQuery = baseQuery.Where(sq.Or{
			sq.ILike{"slug": pattern},
			sq.ILike{"url": pattern},
		})
	}

	// Count query
	countQuery := baseQuery.RemoveColumns().Columns("COUNT(*)")
	sqlStr, args, err := countQuery.ToSql()
	if err != nil {
		return nil, 0, err
	}

	var total int64
	err = r.db.QueryRow(ctx, sqlStr, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// List query with pagination/sorting
	// Strict Sorting Validation
	sortMap := map[string]string{
		"created_at": "created_at",
		"updated_at": "updated_at",
		"slug":       "slug",
		"id":         "id",
	}

	sortByColumn, ok := sortMap[opts.SortBy]
	if !ok {
		sortByColumn = "created_at"
	}

	sortDirection := "DESC"
	if strings.ToUpper(opts.SortOrder) == "ASC" {
		sortDirection = "ASC"
	}

	query := baseQuery.OrderBy(fmt.Sprintf("%s %s", sortByColumn, sortDirection))

	if opts.Page > 0 && opts.PageSize > 0 {
		offset := uint64((opts.Page - 1) * opts.PageSize)
		query = query.Limit(uint64(opts.PageSize)).Offset(offset)
	}

	sqlStr, args, err = query.ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var links []*Link
	for rows.Next() {
		var link Link
		err := rows.Scan(
			&link.ID,
			&link.Slug,
			&link.URL,
			&link.IsActive,
			&link.PasswordHash,
			&link.CreatedAt,
			&link.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		links = append(links, &link)
	}

	return links, total, nil
}
