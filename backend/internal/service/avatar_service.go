package service

import (
	"context"
	"errors"
	"image/color"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/pkg/imageproc"
)

// Avatar limits.
const (
	AvatarSize      = 512        // stored avatars are 512×512 JPEGs
	MaxAvatarUpload = 10 << 20   // bytes of the uploaded file
	MaxAvatarPixels = 25_000_000 // of the uploaded image
	MinAvatarCrop   = 64         // the shortest crop side, in pixels

	avatarJPEGQuality = 85
	avatarContentType = "image/jpeg"
	// Images processed at once: decoding a big one takes up to ~200 MB.
	avatarWorkers = 1
)

// AvatarStore is what the avatar service needs from the database
// (implemented by *repository.AvatarRepository).
type AvatarStore interface {
	Replace(ctx context.Context, userID string, a domain.NewAvatar) (string, error)
	Get(ctx context.Context, id string) (*domain.Avatar, error)
	Delete(ctx context.Context, userID string) error
}

type AvatarService struct {
	avatars AvatarStore
	process func(data []byte, crop *imageproc.Crop, o imageproc.Options) ([]byte, error)
	workers chan struct{}
}

func NewAvatarService(avatars AvatarStore) *AvatarService {
	return &AvatarService{
		avatars: avatars,
		process: imageproc.SquareJPEG,
		workers: make(chan struct{}, avatarWorkers),
	}
}

// Upload turns the image into a square avatar (the crop, or the largest
// centered square without one) and makes it the user's avatar. It returns
// the new avatar's id. Errors: domain.ErrUnsupportedImage,
// domain.ErrImageTooLarge, a *domain.FieldError for an invalid crop.
func (s *AvatarService) Upload(ctx context.Context, userID string, image []byte, crop *domain.Crop) (string, error) {
	if len(image) > MaxAvatarUpload {
		return "", domain.ErrImageTooLarge
	}
	var c *imageproc.Crop
	if crop != nil {
		c = &imageproc.Crop{X: crop.X, Y: crop.Y, Width: crop.Width, Height: crop.Height}
	}

	// Decoding needs a lot of memory, so only a few images at a time.
	select {
	case s.workers <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	jpg, err := s.process(image, c, imageproc.Options{
		Size:       AvatarSize,
		Quality:    avatarJPEGQuality,
		MaxPixels:  MaxAvatarPixels,
		MinCrop:    MinAvatarCrop,
		Background: color.White,
	})
	<-s.workers

	var cropErr *imageproc.CropError
	switch {
	case errors.Is(err, imageproc.ErrUnsupported):
		return "", domain.ErrUnsupportedImage
	case errors.Is(err, imageproc.ErrTooLarge):
		return "", domain.ErrImageTooLarge
	case errors.As(err, &cropErr):
		return "", &domain.FieldError{Field: "crop", Message: cropErr.Reason}
	case err != nil:
		return "", err
	}

	return s.avatars.Replace(ctx, userID, domain.NewAvatar{
		Image: jpg, ContentType: avatarContentType, Width: AvatarSize, Height: AvatarSize,
	})
}

// Get returns an avatar image. domain.ErrNotFound for an unknown or
// malformed id.
func (s *AvatarService) Get(ctx context.Context, id string) (*domain.Avatar, error) {
	if !domain.IsUUID(id) {
		return nil, domain.ErrNotFound
	}
	return s.avatars.Get(ctx, id)
}

// Delete removes the user's avatar, if they have one.
func (s *AvatarService) Delete(ctx context.Context, userID string) error {
	return s.avatars.Delete(ctx, userID)
}
