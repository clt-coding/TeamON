package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/pkg/imageproc"
)

type fakeAvatars struct {
	id     string
	avatar *domain.Avatar
	err    error

	gotUserID string
	gotID     string
	saved     *domain.NewAvatar
}

func (f *fakeAvatars) Replace(_ context.Context, userID string, a domain.NewAvatar) (string, error) {
	f.gotUserID, f.saved = userID, &a
	return f.id, f.err
}

func (f *fakeAvatars) Get(_ context.Context, id string) (*domain.Avatar, error) {
	f.gotID = id
	return f.avatar, f.err
}

func (f *fakeAvatars) Delete(_ context.Context, userID string) error {
	f.gotUserID = userID
	return f.err
}

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 200
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestAvatarUpload(t *testing.T) {
	store := &fakeAvatars{id: "new-id"}
	id, err := NewAvatarService(store).Upload(context.Background(), "u1", pngOf(t, 300, 200), &domain.Crop{X: 50, Y: 0, Width: 200, Height: 200})
	if err != nil || id != "new-id" || store.gotUserID != "u1" {
		t.Fatalf("Upload() = %q, %v", id, err)
	}
	s := store.saved
	cfg, format, err := image.DecodeConfig(bytes.NewReader(s.Image))
	if err != nil || format != "jpeg" || cfg.Width != AvatarSize || cfg.Height != AvatarSize ||
		s.ContentType != "image/jpeg" || s.Width != AvatarSize || s.Height != AvatarSize {
		t.Errorf("saved %s %dx%d (%v) as %+v", format, cfg.Width, cfg.Height, err, s)
	}

	// Without a crop: the centered square.
	if _, err := NewAvatarService(store).Upload(context.Background(), "u1", pngOf(t, 100, 80), nil); err != nil {
		t.Errorf("Upload() without a crop: error = %v", err)
	}
}

func TestAvatarUploadErrors(t *testing.T) {
	var fe *domain.FieldError
	tests := []struct {
		name  string
		image []byte
		crop  *domain.Crop
		check func(error) bool
	}{
		{"too many bytes", make([]byte, MaxAvatarUpload+1), nil, func(err error) bool { return errors.Is(err, domain.ErrImageTooLarge) }},
		{"not an image", []byte("GIF89a?"), nil, func(err error) bool { return errors.Is(err, domain.ErrUnsupportedImage) }},
		{"bad crop", pngOf(t, 100, 100), &domain.Crop{X: 50, Y: 50, Width: 100, Height: 100}, func(err error) bool {
			return errors.As(err, &fe) && fe.Field == "crop" && fe.Message != ""
		}},
	}
	for _, tt := range tests {
		store := &fakeAvatars{}
		_, err := NewAvatarService(store).Upload(context.Background(), "u1", tt.image, tt.crop)
		if !tt.check(err) || store.saved != nil {
			t.Errorf("%s: error = %v, saved %v", tt.name, err, store.saved != nil)
		}
	}

	// Too many pixels, without decoding them.
	svc := NewAvatarService(&fakeAvatars{})
	svc.process = func(_ []byte, _ *imageproc.Crop, o imageproc.Options) ([]byte, error) {
		if o.MaxPixels != MaxAvatarPixels || o.Size != AvatarSize || o.MinCrop != MinAvatarCrop || o.Background != color.White {
			t.Errorf("options = %+v", o)
		}
		return nil, imageproc.ErrTooLarge
	}
	if _, err := svc.Upload(context.Background(), "u1", []byte("x"), nil); !errors.Is(err, domain.ErrImageTooLarge) {
		t.Errorf("too many pixels: error = %v, want ErrImageTooLarge", err)
	}

	svc.process = func([]byte, *imageproc.Crop, imageproc.Options) ([]byte, error) { return nil, errBoom }
	if _, err := svc.Upload(context.Background(), "u1", []byte("x"), nil); !errors.Is(err, errBoom) {
		t.Errorf("unexpected error = %v, want errBoom", err)
	}

	store := &fakeAvatars{err: errBoom}
	if _, err := NewAvatarService(store).Upload(context.Background(), "u1", pngOf(t, 64, 64), nil); !errors.Is(err, errBoom) {
		t.Errorf("database error = %v, want errBoom", err)
	}
}

func TestAvatarUploadWaitsForAWorker(t *testing.T) {
	svc := NewAvatarService(&fakeAvatars{})
	svc.workers <- struct{}{} // every worker busy
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.Upload(ctx, "u1", pngOf(t, 64, 64), nil); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestAvatarGetDelete(t *testing.T) {
	want := &domain.Avatar{ID: listingID}
	store := &fakeAvatars{avatar: want}
	svc := NewAvatarService(store)

	if got, err := svc.Get(context.Background(), listingID); err != nil || got != want || store.gotID != listingID {
		t.Errorf("Get() = %v, %v", got, err)
	}
	store.gotID = ""
	if _, err := svc.Get(context.Background(), "nope"); !errors.Is(err, domain.ErrNotFound) || store.gotID != "" {
		t.Errorf("Get(not a UUID) error = %v; asked the database for %q", err, store.gotID)
	}
	if err := svc.Delete(context.Background(), "u1"); err != nil || store.gotUserID != "u1" {
		t.Errorf("Delete() error = %v for %q", err, store.gotUserID)
	}
}
