package whatsmeow_service

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	codec "github.com/chai2010/webp"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"golang.org/x/image/webp"
)

func testAnimation(frame []byte) []byte {
	b := []byte("RIFF0000WEBP")
	chunk := func(name string, payload []byte) {
		b = append(b, name...)
		b = binary.LittleEndian.AppendUint32(b, uint32(len(payload)))
		b = append(b, payload...)
		if len(payload)%2 != 0 {
			b = append(b, 0)
		}
	}
	chunk("VP8X", []byte{2, 0, 0, 0, 1, 0, 0, 1, 0, 0})
	chunk("ANIM", make([]byte, 6))
	for range 2 {
		chunk("ANMF", append([]byte{0, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 100, 0, 0, 0}, frame[12:]...))
	}
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8))
	return b
}

func TestDownloadedSticker(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	raw, err := codec.EncodeRGBA(img, 80)
	if err != nil {
		t.Fatal(err)
	}
	anim := testAnimation(raw)
	if _, err = webp.Decode(bytes.NewReader(anim)); err == nil {
		t.Fatal("fixture must reproduce the static decoder failure")
	}
	bad := bytes.Clone(anim)
	binary.LittleEndian.PutUint32(bad[48:], 0xffffffff)
	for _, tc := range []struct {
		name               string
		input              []byte
		delta              int
		ext, mime, warning string
	}{
		{"static", raw, 0, ".png", "image/png", ""},
		{"animated", anim, 0, ".webp", "image/webp", ""},
		{"wrong wire size", raw, 1, ".png", "image/png", "Size mismatch detected"},
		{"corrupt", []byte("broken"), 0, ".webp", "image/webp", "Sticker conversion failed"},
		{"oversized chunk", bad, 0, ".webp", "image/webp", "Sticker conversion failed"},
		{"truncated", anim[:len(anim)-1], 0, ".webp", "image/webp", "Sticker conversion failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := editHandlerFixture(t, &whatsmeow.Client{Store: &store.Device{}})
			data, ext, mime := m.prepareDownloadedMedia(tc.input, int64(len(tc.input)+tc.delta), true, "", "")
			if ext != tc.ext || mime != tc.mime {
				t.Fatalf("bad format %s %s", ext, mime)
			}
			if ext == ".png" {
				if _, err := png.Decode(bytes.NewReader(data)); err != nil || len(data) == len(tc.input) {
					t.Fatal("expected converted image with a different length")
				}
			} else if !bytes.Equal(data, tc.input) {
				t.Fatal("original WebP lost")
			}
			log, err := os.ReadFile(filepath.Join(m.config.LogDirectory, m.userID, "instance.log"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if tc.warning == "" && bytes.Contains(log, []byte("WARN")) || tc.warning != "" && !bytes.Contains(log, []byte(tc.warning)) {
				t.Fatal("incorrect warning")
			}
		})
	}
}
func TestOtherDownloadedMedia(t *testing.T) {
	b := []byte("sample")
	data, ext, mime := new(MyClient).prepareDownloadedMedia(b, 0, false, ".ogg", "audio/ogg")
	if !bytes.Equal(data, b) || ext != ".ogg" || mime != "audio/ogg" {
		t.Fatal("non-sticker modified")
	}
}

func TestTransparentExtendedLosslessSticker(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	copy(img.Pix, []byte{0, 0, 0, 0, 128, 0, 0, 128, 0, 255, 0, 255, 0, 0, 255, 255})
	frame, err := codec.EncodeLosslessRGBA(img)
	if err != nil {
		t.Fatal(err)
	}
	if string(frame[12:16]) != "VP8L" {
		t.Fatal("expected VP8L fixture")
	}
	// VP8L carries its alpha internally even when VP8X indicates transparency.
	raw := append([]byte("RIFF0000WEBPVP8X"), 10, 0, 0, 0, 16, 0, 0, 0, 1, 0, 0, 1, 0, 0)
	raw = append(raw, frame[12:]...)
	binary.LittleEndian.PutUint32(raw[4:], uint32(len(raw)-8))
	if stickerFormat(raw) != "extended_alpha" {
		t.Fatal("wrong format")
	}
	data, ext, mime, err := stickerMedia(raw)
	if err != nil || ext != ".png" || mime != "image/png" {
		t.Fatalf("conversion: %s %s %v", ext, mime, err)
	}
	got, err := png.Decode(bytes.NewReader(data))
	if err != nil || got.Bounds() != img.Bounds() {
		t.Fatal("wrong output dimensions")
	}
	for y := range 2 {
		for x := range 2 {
			_, _, _, a := got.At(x, y).RGBA()
			_, _, _, want := img.At(x, y).RGBA()
			if a != want {
				t.Errorf("alpha at %d,%d got %d want %d", x, y, a, want)
			}
		}
	}
}

func TestStickerDiagnosticUsesFixedCategories(t *testing.T) {
	raw := []byte("RIFF0000WEBPprivate!")
	binary.LittleEndian.PutUint32(raw[4:], uint32(len(raw)-8))
	if stickerFormat(raw) != "other" || stickerFormat(raw[:19]) != "unknown" || stickerFormat(append(raw, 0)) != "size_mismatch" {
		t.Fatal("unexpected header classification")
	}
}
