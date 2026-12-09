package repository

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

func TestAvatarReplaceGetDelete(t *testing.T) {
	db := testDB(t)
	avatars := NewAvatarRepository(db)
	ctx := context.Background()
	userID, _ := newCaptain(t, db, nil, []string{}, []string{})

	first, err := avatars.Replace(ctx, userID, domain.NewAvatar{Image: []byte("jpeg-1"), ContentType: "image/jpeg", Width: 512, Height: 512})
	if err != nil || !domain.IsUUID(first) {
		t.Fatalf("Replace() = %q, %v", first, err)
	}
	a, err := avatars.Get(ctx, first)
	if err != nil || a.ID != first || !bytes.Equal(a.Image, []byte("jpeg-1")) || a.ContentType != "image/jpeg" || a.CreatedAt.IsZero() {
		t.Fatalf("Get() = %+v, %v", a, err)
	}

	// A new upload gets a new id; the old URL stops working.
	second, err := avatars.Replace(ctx, userID, domain.NewAvatar{Image: []byte("jpeg-2"), ContentType: "image/jpeg", Width: 512, Height: 512})
	if err != nil || second == first {
		t.Fatalf("second Replace() = %q, %v; want a new id", second, err)
	}
	if _, err := avatars.Get(ctx, first); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("old avatar: error = %v, want ErrNotFound", err)
	}
	if a, err := avatars.Get(ctx, second); err != nil || !bytes.Equal(a.Image, []byte("jpeg-2")) {
		t.Errorf("new avatar = %+v, %v", a, err)
	}

	// The profile points to it.
	p, err := NewProfileRepository(db).GetByUserID(ctx, userID)
	if err != nil || p.AvatarID == nil || *p.AvatarID != second {
		t.Errorf("profile avatar = %v, %v; want %s", p.AvatarID, err, second)
	}

	if err := avatars.Delete(ctx, userID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := avatars.Get(ctx, second); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("after Delete: error = %v, want ErrNotFound", err)
	}
	if err := avatars.Delete(ctx, userID); err != nil {
		t.Errorf("Delete() without an avatar: error = %v, want nil", err)
	}
}

func TestAvatarErrors(t *testing.T) {
	avatars := NewAvatarRepository(testDB(t))
	img := domain.NewAvatar{Image: []byte("x"), ContentType: "image/jpeg", Width: 1, Height: 1}

	if _, err := avatars.Replace(context.Background(), unknownID, img); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown user: error = %v, want ErrNotFound", err)
	}
	if _, err := avatars.Get(context.Background(), unknownID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown avatar: error = %v, want ErrNotFound", err)
	}

	ctx := cancelled()
	if _, err := avatars.Replace(ctx, unknownID, img); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Replace() error = %v, want a database error", err)
	}
	if _, err := avatars.Get(ctx, unknownID); err == nil || errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Get() error = %v, want a database error", err)
	}
	if err := avatars.Delete(ctx, unknownID); err == nil {
		t.Error("Delete() with a cancelled context: no error")
	}
}
