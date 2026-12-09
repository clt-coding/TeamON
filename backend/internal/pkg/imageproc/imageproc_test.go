package imageproc

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
)

var (
	red   = color.RGBA{220, 30, 30, 255}
	green = color.RGBA{30, 200, 30, 255}
	blue  = color.RGBA{30, 30, 220, 255}
	white = color.RGBA{255, 255, 255, 255}
)

func opts() Options {
	return Options{Size: 64, Quality: 95, MaxPixels: 1_000_000, MinCrop: 8, Background: color.White}
}

// paint draws an image whose pixel (x, y) is fill(x, y).
func paint(w, h int, fill func(x, y int) color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, fill(x, y))
		}
	}
	return img
}

// quadrants: red top-left, green top-right, blue bottom-left, white bottom-right.
func quadrants(size int) *image.RGBA {
	return paint(size, size, func(x, y int) color.RGBA {
		switch {
		case x < size/2 && y < size/2:
			return red
		case y < size/2:
			return green
		case x < size/2:
			return blue
		default:
			return white
		}
	})
}

func encodeJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// exifSegment is an APP1 segment with an Exif TIFF holding the given IFD
// entries (tag, type, value), in the given byte order.
func exifSegment(order binary.ByteOrder, entries ...[3]uint16) []byte {
	tiff := make([]byte, 8, 64)
	if order == binary.ByteOrder(binary.LittleEndian) {
		copy(tiff, "II")
	} else {
		copy(tiff, "MM")
	}
	order.PutUint16(tiff[2:], 42)
	order.PutUint32(tiff[4:], 8)
	count := make([]byte, 2)
	order.PutUint16(count, uint16(len(entries)))
	tiff = append(tiff, count...)
	for _, e := range entries {
		entry := make([]byte, 12)
		order.PutUint16(entry, e[0])
		order.PutUint16(entry[2:], e[1])
		order.PutUint32(entry[4:], 1)
		order.PutUint16(entry[8:], e[2])
		tiff = append(tiff, entry...)
	}
	tiff = append(tiff, 0, 0, 0, 0) // no next IFD
	return segment(0xE1, append([]byte("Exif\x00\x00"), tiff...))
}

func segment(marker byte, payload []byte) []byte {
	s := []byte{0xFF, marker, 0, 0}
	binary.BigEndian.PutUint16(s[2:], uint16(len(payload)+2))
	return append(s, payload...)
}

// withSegments puts segments right after the SOI marker of a JPEG.
func withSegments(jpg []byte, segments ...[]byte) []byte {
	out := append([]byte{}, jpg[:2]...)
	for _, s := range segments {
		out = append(out, s...)
	}
	return append(out, jpg[2:]...)
}

func orientationTag(o uint16) [3]uint16 { return [3]uint16{0x0112, 3, o} }

func decodeResult(t *testing.T, data []byte, size int) image.Image {
	t.Helper()
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil || format != "jpeg" {
		t.Fatalf("result is not a JPEG: %s, %v", format, err)
	}
	if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
		t.Fatalf("result is %v, want %dx%d", b, size, size)
	}
	return img
}

// near reports whether two colors differ by little (JPEG is lossy).
func near(c color.Color, want color.RGBA) bool {
	r, g, b, _ := c.RGBA()
	diff := func(a uint32, b uint8) int { return max(int(a>>8)-int(b), int(b)-int(a>>8)) }
	return diff(r, want.R) < 40 && diff(g, want.G) < 40 && diff(b, want.B) < 40
}

// checkQuadrants checks the color in the middle of each quarter of img.
func checkQuadrants(t *testing.T, img image.Image, want [4]color.RGBA) {
	t.Helper()
	n := img.Bounds().Dx()
	points := [4]image.Point{{n / 4, n / 4}, {3 * n / 4, n / 4}, {n / 4, 3 * n / 4}, {3 * n / 4, 3 * n / 4}}
	for i, p := range points {
		if got := img.At(p.X, p.Y); !near(got, want[i]) {
			t.Errorf("pixel %v = %v, want %v", p, got, want[i])
		}
	}
}

func TestSquareJPEGOrientations(t *testing.T) {
	// The stored picture; each orientation says how to turn it for showing.
	src := encodeJPEG(t, quadrants(80))
	tests := []struct {
		orientation uint16
		order       binary.ByteOrder
		want        [4]color.RGBA // top-left, top-right, bottom-left, bottom-right as shown
	}{
		{1, binary.BigEndian, [4]color.RGBA{red, green, blue, white}},
		{2, binary.LittleEndian, [4]color.RGBA{green, red, white, blue}}, // mirrored
		{3, binary.BigEndian, [4]color.RGBA{white, blue, green, red}},    // upside down
		{4, binary.LittleEndian, [4]color.RGBA{blue, white, red, green}}, // mirrored upside down
		{5, binary.BigEndian, [4]color.RGBA{red, blue, green, white}},    // transposed
		{6, binary.LittleEndian, [4]color.RGBA{blue, red, white, green}}, // turned 90° clockwise
		{7, binary.BigEndian, [4]color.RGBA{white, green, blue, red}},    // transversed
		{8, binary.LittleEndian, [4]color.RGBA{green, white, red, blue}}, // turned 90° counter-clockwise
	}
	for _, tt := range tests {
		data := withSegments(src, exifSegment(tt.order, [3]uint16{0x010F, 2, 0}, orientationTag(tt.orientation)))
		out, err := SquareJPEG(data, nil, opts())
		if err != nil {
			t.Fatalf("orientation %d: error = %v", tt.orientation, err)
		}
		t.Run(string(rune('0'+tt.orientation)), func(t *testing.T) {
			checkQuadrants(t, decodeResult(t, out, 64), tt.want)
		})
	}
}

func TestSquareJPEGCropOfRotatedPhoto(t *testing.T) {
	// Stored 120x80: left half red, right half blue. Turned clockwise for
	// showing (orientation 6) it is 80x120: red on top, blue below.
	stored := paint(120, 80, func(x, _ int) color.RGBA {
		if x < 60 {
			return red
		}
		return blue
	})
	data := withSegments(encodeJPEG(t, stored), exifSegment(binary.BigEndian, orientationTag(6)))

	for _, tt := range []struct {
		crop Crop
		want color.RGBA
	}{
		{Crop{X: 0, Y: 0, Width: 60, Height: 60}, red},
		{Crop{X: 20, Y: 60, Width: 60, Height: 60}, blue},
	} {
		out, err := SquareJPEG(data, &tt.crop, opts())
		if err != nil {
			t.Fatalf("crop %+v: error = %v", tt.crop, err)
		}
		checkQuadrants(t, decodeResult(t, out, 64), [4]color.RGBA{tt.want, tt.want, tt.want, tt.want})
	}

	// x+width fits the stored width (120) but not the shown one (80).
	var ce *CropError
	if _, err := SquareJPEG(data, &Crop{X: 40, Y: 0, Width: 60, Height: 60}, opts()); !errors.As(err, &ce) {
		t.Errorf("crop outside the shown image: error = %v, want a CropError", err)
	}
}

func TestSquareJPEGDefaultCropIsCentered(t *testing.T) {
	// 120x80: green, red, blue stripes 20, 80 and 20 pixels wide.
	img := paint(120, 80, func(x, _ int) color.RGBA {
		switch {
		case x < 20:
			return green
		case x < 100:
			return red
		default:
			return blue
		}
	})
	out, err := SquareJPEG(encodePNG(t, img), nil, opts())
	if err != nil {
		t.Fatal(err)
	}
	result := decodeResult(t, out, 64)
	for _, x := range []int{1, 32, 62} {
		if got := result.At(x, 32); !near(got, red) {
			t.Errorf("pixel (%d, 32) = %v, want red", x, got)
		}
	}
}

func TestSquareJPEGTransparentPNG(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 40, 40)) // fully transparent
	for y := 20; y < 40; y++ {
		for x := range 40 {
			img.Set(x, y, blue)
		}
	}
	out, err := SquareJPEG(encodePNG(t, img), nil, opts())
	if err != nil {
		t.Fatal(err)
	}
	checkQuadrants(t, decodeResult(t, out, 64), [4]color.RGBA{white, white, blue, blue})
}

func TestSquareJPEGFormats(t *testing.T) {
	var g bytes.Buffer
	if err := gif.Encode(&g, quadrants(40), nil); err != nil {
		t.Fatal(err)
	}
	out, err := SquareJPEG(g.Bytes(), nil, opts())
	if err != nil {
		t.Fatalf("GIF: error = %v", err)
	}
	checkQuadrants(t, decodeResult(t, out, 64), [4]color.RGBA{red, green, blue, white})

	// A 1x1 lossless WebP.
	webp, _ := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	o := opts()
	o.MinCrop = 1
	if _, err := SquareJPEG(webp, nil, o); err != nil {
		t.Errorf("WebP: error = %v", err)
	}
}

func TestSquareJPEGErrors(t *testing.T) {
	jpg := encodeJPEG(t, quadrants(40))
	small := opts()
	small.MaxPixels = 40*40 - 1

	tests := []struct {
		name string
		data []byte
		crop *Crop
		o    Options
		want error
	}{
		{"not an image", []byte("hello"), nil, opts(), ErrUnsupported},
		{"cut off", jpg[:len(jpg)/2], nil, opts(), ErrUnsupported},
		{"too many pixels", jpg, nil, small, ErrTooLarge},
	}
	for _, tt := range tests {
		if _, err := SquareJPEG(tt.data, tt.crop, tt.o); !errors.Is(err, tt.want) {
			t.Errorf("%s: error = %v, want %v", tt.name, err, tt.want)
		}
	}

	crops := map[string]*Crop{
		"crop too small":   {X: 0, Y: 0, Width: 7, Height: 7},
		"negative x":       {X: -1, Y: 0, Width: 20, Height: 20},
		"negative y":       {X: 0, Y: -1, Width: 20, Height: 20},
		"past the right":   {X: 21, Y: 0, Width: 20, Height: 20},
		"past the bottom":  {X: 0, Y: 21, Width: 20, Height: 20},
		"wider than image": {X: 0, Y: 0, Width: 41, Height: 41},
		"not square, wide": {X: 0, Y: 0, Width: 30, Height: 20},
		"not square, tall": {X: 0, Y: 0, Width: 20, Height: 30},
		"image below min":  nil,
	}
	for name, crop := range crops {
		o := opts()
		if crop == nil {
			o.MinCrop = 41
		}
		_, err := SquareJPEG(jpg, crop, o)
		var ce *CropError
		if !errors.As(err, &ce) || ce.Reason == "" || ce.Error() != "imageproc: "+ce.Reason {
			t.Errorf("%s: error = %v, want a CropError", name, err)
		}
	}

	// Crop tools round, so a pixel or two off square is fine.
	if _, err := SquareJPEG(jpg, &Crop{X: 0, Y: 0, Width: 40, Height: 38}, opts()); err != nil {
		t.Errorf("almost square crop: error = %v", err)
	}
}

func TestExifOrientation(t *testing.T) {
	jpg := encodeJPEG(t, quadrants(16))
	xmp := segment(0xE1, []byte("http://ns.adobe.com/xap/1.0/\x00<x/>"))
	be := binary.BigEndian

	tests := []struct {
		name string
		data []byte
		want int
	}{
		{"not a JPEG", []byte("PNG"), 1},
		{"no EXIF", jpg, 1},
		{"after other APP1", withSegments(jpg, xmp, exifSegment(be, orientationTag(8))), 8},
		{"only SOI", []byte{0xFF, 0xD8}, 1},
		{"length too short", []byte{0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x01}, 1},
		{"length past the end", []byte{0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x40, 0x00}, 1},
		{"ends after a segment", append([]byte{0xFF, 0xD8}, xmp...), 1},
		{"orientation 0", withSegments(jpg, exifSegment(be, orientationTag(0))), 1},
		{"orientation 9", withSegments(jpg, exifSegment(be, orientationTag(9))), 1},
		{"wrong type", withSegments(jpg, exifSegment(be, [3]uint16{0x0112, 4, 6})), 1},
		{"no orientation tag", withSegments(jpg, exifSegment(be, [3]uint16{0x010F, 2, 0})), 1},
		{"short TIFF", withSegments(jpg, segment(0xE1, []byte("Exif\x00\x00MM"))), 1},
		{"unknown byte order", withSegments(jpg, segment(0xE1, []byte("Exif\x00\x00XX\x00\x2a\x00\x00\x00\x08"))), 1},
		{"IFD before the header", withSegments(jpg, segment(0xE1, []byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x04"))), 1},
		{"IFD past the end", withSegments(jpg, segment(0xE1, []byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x40"))), 1},
		{"entries cut off", withSegments(jpg, segment(0xE1, []byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x02\x01\x12"))), 1},
	}
	for _, tt := range tests {
		if got := exifOrientation(tt.data); got != tt.want {
			t.Errorf("%s: exifOrientation() = %d, want %d", tt.name, got, tt.want)
		}
	}
}
