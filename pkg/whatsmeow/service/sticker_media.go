package whatsmeow_service

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"

	"golang.org/x/image/webp"
)

func (m *MyClient) prepareDownloadedMedia(raw []byte, expected int64, sticker bool, ext, mime string) ([]byte, string, string) {
	// The sender declares the wire size, not the size of a converted PNG.
	if expected > 0 && int64(len(raw)) != expected {
		m.loggerWrapper.GetLogger(m.userID).LogWarn("[%s] Size mismatch detected - Expected: %d, Got: %d", m.userID, expected, len(raw))
	}
	if !sticker {
		return raw, ext, mime
	}
	data, ext, mime, err := stickerMedia(raw)
	if err != nil {
		m.loggerWrapper.GetLogger(m.userID).LogWarn("[%s] Sticker conversion failed, keeping original format=%s bytes=%d", m.userID, stickerFormat(raw), len(raw))
	}
	return data, ext, mime
}

// Keep untrusted FourCCs and decoder errors out of the diagnostic.
func stickerFormat(b []byte) string {
	if len(b) < 20 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return "unknown"
	}
	if int64(binary.LittleEndian.Uint32(b[4:])) != int64(len(b)-8) {
		return "size_mismatch"
	}
	switch string(b[12:16]) {
	case "VP8 ":
		return "vp8"
	case "VP8L":
		return "vp8l"
	case "VP8X":
		if len(b) < 30 || binary.LittleEndian.Uint32(b[16:]) != 10 {
			return "invalid_header"
		}
		if b[20]&2 != 0 {
			return "animation"
		}
		if b[20]&16 != 0 {
			return "extended_alpha"
		}
		return "extended"
	default:
		return "other"
	}
}

// Preserve animations. The static decoder does not support animation frames.
// Require a complete RIFF container, VP8X animation flag, animation header and frame.
func animatedSticker(b []byte) bool {
	if len(b) < 30 || string(b[:4]) != "RIFF" || int64(binary.LittleEndian.Uint32(b[4:])) != int64(len(b)-8) ||
		string(b[8:16]) != "WEBPVP8X" || binary.LittleEndian.Uint32(b[16:]) != 10 || b[20]&2 == 0 {
		return false
	}
	var header, frame bool
	for chunks := b[30:]; len(chunks) > 0; {
		if len(chunks) < 8 {
			return false
		}
		size := int64(binary.LittleEndian.Uint32(chunks[4:]))
		next := 8 + size + (size & 1)
		if next > int64(len(chunks)) {
			return false
		}
		switch string(chunks[:4]) {
		case "ANIM":
			if header || size != 6 {
				return false
			}
			header = true
		case "ANMF":
			if !header || size < 24 {
				return false
			}
			frame = true
		}
		chunks = chunks[next:]
	}
	return frame
}

func stickerMedia(raw []byte) ([]byte, string, string, error) {
	if animatedSticker(raw) {
		return raw, ".webp", "image/webp", nil
	}
	img, err := webp.Decode(bytes.NewReader(raw))
	if err != nil {
		return raw, ".webp", "image/webp", fmt.Errorf("decode WebP: %w", err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return raw, ".webp", "image/webp", fmt.Errorf("encode PNG: %w", err)
	}
	return buf.Bytes(), ".png", "image/png", nil
}
