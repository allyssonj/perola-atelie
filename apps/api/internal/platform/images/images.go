// Package images prepara uma foto enviada pelo painel: confere o tipo pelo
// conteúdo, limita o tamanho, aplica a rotação do EXIF e regrava, sem nenhum
// metadado (fotos de celular carregam localização).
package images

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // registra o decodificador
)

const (
	// MaxBytes é o tamanho máximo do arquivo enviado.
	MaxBytes = 10 << 20
	// maxPixels barra "bombas": arquivo pequeno que ocupa gigabytes aberto.
	maxPixels = 40_000_000
	maxSide   = 1600
	// Uma tira de 1x40.000.000 passa em maxPixels, mas o redimensionamento
	// reserva memória proporcional à altura da origem.
	maxSourceSide = 20_000
)

// Erros que viram mensagem para quem enviou.
var (
	ErrTooLarge    = errors.New("images: arquivo grande demais")
	ErrUnsupported = errors.New("images: formato não aceito")
)

// decoding limita quantas fotos ficam abertas na memória ao mesmo tempo.
var decoding = make(chan struct{}, 2)

// Image é a foto pronta para guardar.
type Image struct {
	Data          []byte
	ContentType   string
	Ext           string
	Width, Height int
}

// Process devolve JPEG (fotos) ou PNG (quando há transparência).
func Process(ctx context.Context, r io.Reader) (Image, error) {
	var out Image
	raw, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return out, fmt.Errorf("images: ler: %w", err)
	}
	if len(raw) > MaxBytes {
		return out, ErrTooLarge
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png" && format != "webp") {
		return out, ErrUnsupported
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxPixels/cfg.Height || max(cfg.Width, cfg.Height) > maxSourceSide {
		return out, ErrTooLarge
	}

	select {
	case decoding <- struct{}{}:
		defer func() { <-decoding }()
	case <-ctx.Done():
		return out, ctx.Err()
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return out, ErrUnsupported
	}

	w, h := cfg.Width, cfg.Height
	if long := max(w, h); long > maxSide {
		w, h = max(w*maxSide/long, 1), max(h*maxSide/long, 1)
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(img, img.Bounds(), src, src.Bounds(), draw.Src, nil)
	if format == "jpeg" {
		img = orient(img, exifOrientation(raw))
	}

	var buf bytes.Buffer
	if img.Opaque() {
		out.ContentType, out.Ext = "image/jpeg", ".jpg"
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	} else {
		out.ContentType, out.Ext = "image/png", ".png"
		err = png.Encode(&buf, img)
	}
	if err != nil {
		return out, fmt.Errorf("images: regravar: %w", err)
	}
	out.Data, out.Width, out.Height = buf.Bytes(), img.Rect.Dx(), img.Rect.Dy()
	return out, nil
}

// orient aplica a orientação do EXIF (1 a 8), que se perde ao regravar.
func orient(src *image.NRGBA, o int) *image.NRGBA {
	if o < 2 || o > 8 {
		return src
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := range h {
		for x := range w {
			var dx, dy int
			switch o {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.SetNRGBA(dx, dy, src.NRGBAAt(x, y))
		}
	}
	return dst
}

// exifOrientation lê a tag 0x0112 do bloco Exif de um JPEG; 1 quando não há.
func exifOrientation(b []byte) int {
	for i := 2; i+4 <= len(b) && b[i] == 0xFF; {
		marker, size := b[i+1], int(binary.BigEndian.Uint16(b[i+2:]))
		if marker == 0xDA || size < 2 || i+2+size > len(b) {
			break
		}
		seg := b[i+4 : i+2+size]
		i += 2 + size
		if marker != 0xE1 || len(seg) < 14 || string(seg[:6]) != "Exif\x00\x00" {
			continue
		}
		tiff := seg[6:]
		var order binary.ByteOrder = binary.BigEndian
		if tiff[0] == 'I' {
			order = binary.LittleEndian
		}
		ifd := int(order.Uint32(tiff[4:]))
		if ifd < 8 || ifd > len(tiff)-2 {
			break
		}
		for n, p := int(order.Uint16(tiff[ifd:])), ifd+2; n > 0 && p+12 <= len(tiff); n, p = n-1, p+12 {
			if order.Uint16(tiff[p:]) == 0x0112 {
				return int(order.Uint16(tiff[p+8:]))
			}
		}
		break
	}
	return 1
}
