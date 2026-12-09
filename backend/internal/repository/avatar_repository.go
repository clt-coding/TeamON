package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

type AvatarRepository struct {
	db DBTX
}

func NewAvatarRepository(db DBTX) *AvatarRepository {
	return &AvatarRepository{db: db}
}

// Replace stores the user's avatar instead of the old one and returns its
// new id (a new id for every upload, so cached URLs never show a stale
// image). domain.ErrNotFound when the user doesn't exist.
func (r *AvatarRepository) Replace(ctx context.Context, userID string, a domain.NewAvatar) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		insert into avatars (user_id, image, content_type, width, height)
		values ($1, $2, $3, $4, $5)
		on conflict (user_id) do update set
			id           = gen_random_uuid(),
			image        = excluded.image,
			content_type = excluded.content_type,
			width        = excluded.width,
			height       = excluded.height,
			created_at   = now()
		returning id::text`, userID, a.Image, a.ContentType, a.Width, a.Height).Scan(&id)
	if isForeignKeyViolation(err, "avatars_user_id_fkey") {
		return "", domain.ErrNotFound
	}
	return id, err
}

// Get returns an avatar by its id (a UUID), or domain.ErrNotFound.
func (r *AvatarRepository) Get(ctx context.Context, id string) (*domain.Avatar, error) {
	var a domain.Avatar
	err := r.db.QueryRow(ctx, `
		select id::text, image, content_type, created_at
		from avatars
		where id = $1`, id).Scan(&a.ID, &a.Image, &a.ContentType, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// Delete removes the user's avatar. Having none is not an error.
func (r *AvatarRepository) Delete(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `delete from avatars where user_id = $1`, userID)
	return err
}
