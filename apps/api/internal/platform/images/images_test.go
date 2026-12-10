package images

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func encodeJPEG(t testing.TB, w, h, orientation int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.NRGBA{B: 255, A: 255}
			if x < w/2 { // metade esquerda vermelha: mostra para onde girou
				c = color.NRGBA{R: 255, A: 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	if orientation == 0 {
		return buf.Bytes()
	}
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, byte(orientation), 0, 0, 0, 0, 0, 0}
	seg := append([]byte("Exif\x00\x00"), tiff...)
	seg = append(seg, "GPS-SECRETO"...)
	app1 := binary.BigEndian.AppendUint16([]byte{0xFF, 0xE1}, uint16(len(seg)+2))
	out := append([]byte{0xFF, 0xD8}, append(app1, seg...)...)
	return append(out, buf.Bytes()[2:]...)
}

func TestProcess_orientsAndStripsMetadata(t *testing.T) {
	t.Parallel()
	got, err := Process(t.Context(), bytes.NewReader(encodeJPEG(t, 40, 20, 6)))
	if err != nil {
		t.Fatal(err)
	}
	if got.Width != 20 || got.Height != 40 || got.Ext != ".jpg" {
		t.Fatalf("%dx%d %s", got.Width, got.Height, got.Ext)
	}
	if bytes.Contains(got.Data, []byte("Exif")) || bytes.Contains(got.Data, []byte("GPS-SECRETO")) {
		t.Error("metadados sobreviveram")
	}
	img, err := jpeg.Decode(bytes.NewReader(got.Data))
	if err != nil {
		t.Fatal(err)
	}
	// Orientação 6 = girar 90° no sentido horário: a esquerda vira o topo.
	if r, _, b, _ := img.At(10, 5).RGBA(); r < b {
		t.Error("topo deveria ser vermelho")
	}
	if r, _, b, _ := img.At(10, 35).RGBA(); b < r {
		t.Error("base deveria ser azul")
	}
}

func TestProcess_resizeAndTransparency(t *testing.T) {
	t.Parallel()
	got, err := Process(t.Context(), bytes.NewReader(encodeJPEG(t, 3200, 800, 0)))
	if err != nil || got.Width != 1600 || got.Height != 400 {
		t.Fatalf("%dx%d %v", got.Width, got.Height, err)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		t.Fatal(err)
	}
	got, err = Process(t.Context(), &buf)
	if err != nil || got.ContentType != "image/png" {
		t.Fatalf("%s %v", got.ContentType, err)
	}
}

func TestProcess_refuses(t *testing.T) {
	t.Parallel()
	// Só o cabeçalho de um PNG de 65536×65536: 33 bytes, 17 GB depois de aberto.
	ihdr := []byte("IHDR\x00\x01\x00\x00\x00\x01\x00\x00\x08\x02\x00\x00\x00")
	bomb := append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0d"), ihdr...)
	bomb = binary.BigEndian.AppendUint32(bomb, crc32.ChecksumIEEE(ihdr))
	// 1×40.000.000: poucos pixels por linha, linhas demais.
	tall := []byte("IHDR\x00\x00\x00\x01\x02\x62\x5a\x00\x08\x02\x00\x00\x00")
	strip := append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0d"), tall...)
	strip = binary.BigEndian.AppendUint32(strip, crc32.ChecksumIEEE(tall))
	for name, c := range map[string]struct {
		data []byte
		want error
	}{
		"tira":         {strip, ErrTooLarge},
		"não é imagem": {[]byte("<svg onload=alert(1)>"), ErrUnsupported},
		"gif":          {[]byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), ErrUnsupported},
		"bytes demais": {make([]byte, MaxBytes+1), ErrTooLarge},
		"pixels":       {bomb, ErrTooLarge},
		"truncada":     {encodeJPEG(t, 40, 20, 0)[:200], ErrUnsupported},
	} {
		if _, err := Process(t.Context(), bytes.NewReader(c.data)); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, quero %v", name, err, c.want)
		}
	}
}

func FuzzExifOrientation(f *testing.F) {
	f.Add(encodeJPEG(f, 4, 4, 6))
	f.Add([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0xFF, 0xFF})
	f.Fuzz(func(_ *testing.T, b []byte) { exifOrientation(b) })
}
