package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // WebP lesen; geschrieben wird JPEG oder PNG
)

var bildBreiten = []int{480, 960, 1600}

const bildPunkteMax = 40_000_000

// höchstens zwei Bilder gleichzeitig rechnen
var bildPlaetze = make(chan struct{}, 2)

var errOriginal = errors.New("Original ausliefern")

// verkleinert liefert die Datei in der gewünschten Breite und legt sie daneben
// ab. Geht das nicht, bleibt es beim Original.
func verkleinert(original, typ, breite string) (pfad, neuerTyp string, err error) {
	b, err := strconv.Atoi(breite)
	if err != nil || !slices.Contains(bildBreiten, b) {
		return "", "", errOriginal
	}
	switch typ {
	case "image/jpeg":
		neuerTyp = "image/jpeg"
	case "image/png", "image/webp":
		neuerTyp = "image/png"
	default:
		return "", "", errOriginal // GIF verlöre die Bewegung, AVIF liest Go nicht
	}
	pfad = original + "-" + strconv.Itoa(b)
	if _, err := os.Stat(pfad); err == nil {
		return pfad, neuerTyp, nil
	}
	bildPlaetze <- struct{}{}
	defer func() { <-bildPlaetze }()

	f, err := os.Open(original)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	c, _, err := image.DecodeConfig(f)
	if err != nil || c.Width <= 0 || c.Height <= 0 || int64(c.Width)*int64(c.Height) > bildPunkteMax {
		return "", "", errOriginal
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", "", err
	}
	// Das Neuschreiben verliert das EXIF, deshalb werden Handyfotos hier
	// wirklich gedreht. Ab 5 liegen sie quer, Breite und Höhe tauschen.
	lage := 1
	if typ == "image/jpeg" {
		lage = ausrichtung(f)
	}
	breit, hoch := c.Width, c.Height
	if lage >= 5 {
		breit, hoch = hoch, breit
	}
	if breit <= b {
		return "", "", errOriginal
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", "", err
	}
	quelle, _, err := image.Decode(f)
	if err != nil {
		return "", "", errOriginal
	}
	zb, zh := b, max(1, int(int64(hoch)*int64(b)/int64(breit)))
	if lage >= 5 {
		zb, zh = zh, zb
	}
	ziel := image.NewRGBA(image.Rect(0, 0, zb, zh))
	draw.ApproxBiLinear.Scale(ziel, ziel.Bounds(), quelle, quelle.Bounds(), draw.Src, nil)
	ziel = gerade(ziel, lage)

	t, err := os.CreateTemp(filepath.Dir(original), ".bild-*")
	if err != nil {
		return "", "", err
	}
	defer os.Remove(t.Name())
	if neuerTyp == "image/jpeg" {
		err = jpeg.Encode(t, ziel, &jpeg.Options{Quality: 84})
	} else {
		err = png.Encode(t, ziel)
	}
	if e := t.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "", "", err
	}
	if err := os.Rename(t.Name(), pfad); err != nil {
		return "", "", err
	}
	return pfad, neuerTyp, nil
}

// gerade dreht und spiegelt ein Bild aus der EXIF-Lage in die Ansicht.
func gerade(q *image.RGBA, lage int) *image.RGBA {
	if lage < 2 || lage > 8 {
		return q
	}
	w, h := q.Rect.Dx(), q.Rect.Dy()
	zb, zh := w, h
	if lage >= 5 {
		zb, zh = h, w
	}
	z := image.NewRGBA(image.Rect(0, 0, zb, zh))
	for y := range zh {
		for x := range zb {
			var qx, qy int
			switch lage {
			case 2:
				qx, qy = w-1-x, y
			case 3:
				qx, qy = w-1-x, h-1-y
			case 4:
				qx, qy = x, h-1-y
			case 5:
				qx, qy = y, x
			case 6:
				qx, qy = y, h-1-x
			case 7:
				qx, qy = w-1-y, h-1-x
			case 8:
				qx, qy = w-1-y, x
			}
			copy(z.Pix[z.PixOffset(x, y):][:4], q.Pix[q.PixOffset(qx, qy):][:4])
		}
	}
	return z
}

// ausrichtung liest die Lage (1 bis 8) aus dem EXIF-Teil eines JPEG, sonst 1.
func ausrichtung(r io.Reader) int {
	b := bufio.NewReader(r)
	var kopf [4]byte
	if _, err := io.ReadFull(b, kopf[:2]); err != nil || kopf[0] != 0xff || kopf[1] != 0xd8 {
		return 1
	}
	for range 32 {
		if _, err := io.ReadFull(b, kopf[:]); err != nil || kopf[0] != 0xff || kopf[1] == 0xda {
			return 1
		}
		n := int(binary.BigEndian.Uint16(kopf[2:])) - 2
		if n < 0 {
			return 1
		}
		d := make([]byte, n)
		if _, err := io.ReadFull(b, d); err != nil {
			return 1
		}
		if kopf[1] != 0xe1 || n < 14 || string(d[:6]) != "Exif\x00\x00" {
			continue
		}
		t := d[6:]
		var o binary.ByteOrder = binary.BigEndian
		if string(t[:2]) == "II" {
			o = binary.LittleEndian
		}
		ab := int64(o.Uint32(t[4:]))
		if ab+2 > int64(len(t)) {
			return 1
		}
		p := int(ab)
		anzahl := int(o.Uint16(t[p:]))
		for i := 0; i < anzahl; i++ {
			e := p + 2 + 12*i
			if e+12 > len(t) {
				return 1
			}
			if o.Uint16(t[e:]) == 0x0112 {
				if l := int(o.Uint16(t[e+8:])); l >= 1 && l <= 8 {
					return l
				}
				return 1
			}
		}
		return 1
	}
	return 1
}
