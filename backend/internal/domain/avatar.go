package domain

import "time"

// Avatar is a stored profile picture, already cropped and scaled.
type Avatar struct {
	ID          string
	Image       []byte
	ContentType string
	CreatedAt   time.Time
}

// NewAvatar is a processed image to store.
type NewAvatar struct {
	Image       []byte
	ContentType string
	Width       int
	Height      int
}

// Crop is the part of an uploaded image the player picked, in pixels of the
// image as it is shown (after its EXIF rotation). It should be square.
type Crop struct {
	X      int
	Y      int
	Width  int
	Height int
}

// AvatarURL is the API path of an avatar image.
func AvatarURL(id string) string {
	return "/api/v1/avatars/" + id
}
