// Package imageproc turns an uploaded picture into a square avatar. It
// decodes JPEG, PNG, GIF and WebP, turns phone photos upright (EXIF
// orientation), cuts out the square the user picked, scales it and encodes a
// new JPEG, so nothing of the original file (e.g. its GPS position) is kept.
package imageproc

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif" // registers the GIF decoder
	"image/jpeg"
	_ "image/png" // registers the PNG decoder

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // registers the WebP decoder
)

// Options of SquareJPEG.
type Options struct {
	Size       int         // width and height of the result, at most 65535
	Quality    int         // JPEG quality, 1-100
	MaxPixels  int         // bigger images are refused: decoding takes ~4 bytes per pixel
	MinCrop    int         // the shortest allowed crop side
	Background color.Color // shown behind transparent pixels
}

// Crop is a rectangle in pixels of the image as it is shown (upright).
type Crop struct {
	X, Y, Width, Height int
}

var (
	// ErrUnsupported: the data isn't a JPEG, PNG, GIF or WebP image, or is damaged.
	ErrUnsupported = errors.New("imageproc: not a supported image")
	// ErrTooLarge: the image has more than Options.MaxPixels pixels.
	ErrTooLarge = errors.New("imageproc: too many pixels")
)

// CropError means the crop doesn't fit the image or isn't square. Reason is
// safe to show to users.
type CropError struct {
	Reason string
}

func (e *CropError) Error() string {
	return "imageproc: " + e.Reason
}

// SquareJPEG makes a Size×Size JPEG of the crop (nil: the largest centered
// square). Errors: ErrUnsupported, ErrTooLarge or a *CropError.
func SquareJPEG(data []byte, crop *Crop, o Options) ([]byte, error) {
	// The header is enough to refuse an image before decoding it.
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 {
		return nil, ErrUnsupported
	}
	if cfg.Width > o.MaxPixels/cfg.Height {
		return nil, ErrTooLarge
	}

	orientation := 1
	if format == "jpeg" {
		orientation = exifOrientation(data)
	}
	shownW, shownH := cfg.Width, cfg.Height
	if orientation >= 5 { // turned by 90°
		shownW, shownH = shownH, shownW
	}
	area, err := cropArea(crop, shownW, shownH, o.MinCrop)
	if err != nil {
		return nil, err
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}

	// Scale the crop as stored, then turn the small result upright: cheaper
	// than turning the whole photo.
	stored := storedRect(area, orientation, cfg.Width, cfg.Height).Add(src.Bounds().Min)
	scaled := image.NewRGBA(image.Rect(0, 0, o.Size, o.Size))
	draw.Draw(scaled, scaled.Bounds(), image.NewUniform(o.Background), image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, stored, draw.Over, nil)

	var out bytes.Buffer
	// Encoding a valid image into a bytes.Buffer can't fail.
	_ = jpeg.Encode(&out, upright(scaled, orientation), &jpeg.Options{Quality: o.Quality})
	return out.Bytes(), nil
}

// cropArea checks the crop against the shown image size; nil gives the
// largest centered square.
func cropArea(c *Crop, w, h, minSide int) (image.Rectangle, error) {
	if c == nil {
		side := min(w, h)
		if side < minSide {
			return image.Rectangle{}, &CropError{fmt.Sprintf("the image must be at least %d×%d pixels", minSide, minSide)}
		}
		x, y := (w-side)/2, (h-side)/2
		return image.Rect(x, y, x+side, y+side), nil
	}
	if c.Width < minSide || c.Height < minSide {
		return image.Rectangle{}, &CropError{fmt.Sprintf("the crop must be at least %d×%d pixels", minSide, minSide)}
	}
	if c.X < 0 || c.Y < 0 || c.Width > w || c.Height > h || c.X > w-c.Width || c.Y > h-c.Height {
		return image.Rectangle{}, &CropError{fmt.Sprintf("the crop must be inside the %d×%d image", w, h)}
	}
	// Crop tools round to whole pixels, so allow a small difference.
	if diff := c.Width - c.Height; diff > max(2, c.Width/100) || -diff > max(2, c.Height/100) {
		return image.Rectangle{}, &CropError{"the crop must be square"}
	}
	return image.Rect(c.X, c.Y, c.X+c.Width, c.Y+c.Height), nil
}

// storedPoint maps a pixel of the shown image to the stored one, for an EXIF
// orientation; w and h are the stored size.
func storedPoint(orientation, x, y, w, h int) (int, int) {
	switch orientation {
	case 2: // mirrored
		return w - 1 - x, y
	case 3: // upside down
		return w - 1 - x, h - 1 - y
	case 4: // mirrored upside down
		return x, h - 1 - y
	case 5: // mirrored, turned left
		return y, x
	case 6: // turned left: shown turned 90° clockwise
		return y, h - 1 - x
	case 7: // mirrored, turned right
		return w - 1 - y, h - 1 - x
	case 8: // turned right: shown turned 90° counter-clockwise
		return w - 1 - y, x
	default:
		return x, y
	}
}

// storedRect maps a rectangle of the shown image to the stored one.
func storedRect(r image.Rectangle, orientation, w, h int) image.Rectangle {
	x0, y0 := storedPoint(orientation, r.Min.X, r.Min.Y, w, h)
	x1, y1 := storedPoint(orientation, r.Max.X-1, r.Max.Y-1, w, h)
	return image.Rect(min(x0, x1), min(y0, y1), max(x0, x1)+1, max(y0, y1)+1)
}

// upright turns a square image, still as stored, the way it is shown.
func upright(img *image.RGBA, orientation int) image.Image {
	if orientation < 2 || orientation > 8 {
		return img
	}
	n := img.Bounds().Dx()
	out := image.NewRGBA(img.Bounds())
	for y := range n {
		for x := range n {
			sx, sy := storedPoint(orientation, x, y, n, n)
			out.SetRGBA(x, y, img.RGBAAt(sx, sy))
		}
	}
	return out
}
