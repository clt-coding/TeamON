package imageproc

import (
	"bytes"
	"encoding/binary"
)

// exifOrientation returns the EXIF orientation of a JPEG (1-8; 1 = upright),
// or 1 when it has none or it can't be read.
func exifOrientation(data []byte) int {
	// A JPEG is SOI (FF D8) and segments: FF, a marker, a 2-byte length that
	// counts itself, the payload. EXIF is in APP1 (FF E1), before the image
	// data starts (SOS, FF DA).
	if !bytes.HasPrefix(data, []byte{0xFF, 0xD8}) {
		return 1
	}
	for i := 2; i+4 <= len(data) && data[i] == 0xFF && data[i+1] != 0xDA; {
		end := i + 2 + int(binary.BigEndian.Uint16(data[i+2:]))
		if end < i+4 || end > len(data) {
			return 1
		}
		if payload := data[i+4 : end]; data[i+1] == 0xE1 && bytes.HasPrefix(payload, []byte("Exif\x00\x00")) {
			return tiffOrientation(payload[6:])
		}
		i = end
	}
	return 1
}

// tiffOrientation reads tag 0x0112 (Orientation) from the first IFD of the
// TIFF structure inside EXIF.
func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	ifd := uint64(order.Uint32(t[4:]))
	if ifd < 8 || ifd+2 > uint64(len(t)) {
		return 1
	}
	entries := t[ifd+2:]
	for range order.Uint16(t[ifd:]) {
		if len(entries) < 12 {
			return 1
		}
		// tag (2), type (2; 3 = SHORT), count (4), value (2 + padding)
		if order.Uint16(entries) == 0x0112 && order.Uint16(entries[2:]) == 3 {
			if o := order.Uint16(entries[8:]); o >= 1 && o <= 8 {
				return int(o)
			}
			return 1
		}
		entries = entries[12:]
	}
	return 1
}
