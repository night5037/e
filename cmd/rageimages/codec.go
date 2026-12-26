package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
)

var errImage = errors.New("invalid image or image processing limit exceeded")

// Abort a large re-encode without growing an unbounded output buffer.
type encodedImage struct{ buf bytes.Buffer }

func (e *encodedImage) Write(p []byte) (int, error) {
	if len(p) > 24<<20-e.buf.Len() {
		return 0, errImage
	}
	return e.buf.Write(p)
}

func normalize(data []byte, format string, maxSide int) ([]byte, error) {
	if len(data) > 5<<20 || maxSide < 0 || maxSide > 8192 {
		return nil, errImage
	}
	switch format {
	case "", "png", "jpeg", "gif":
	default:
		return nil, errImage
	}
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 12000000 {
		return nil, errImage
	}
	w, h := cfg.Width, cfg.Height
	if side := max(w, h); maxSide > 0 && side > maxSide {
		w = max(1, (w*maxSide+side/2)/side)
		h = max(1, (h*maxSide+side/2)/side)
	}
	var out encodedImage
	var src image.Image
	switch kind {
	case "gif":
		if !safeGIF(data, cfg.Width, cfg.Height) {
			return nil, errImage
		}
		anim, err := gif.DecodeAll(bytes.NewReader(data))
		if err != nil {
			return nil, errImage
		}
		if format == "" || format == "gif" {
			if w != cfg.Width || h != cfg.Height {
				shrinkGIF(anim, w, h)
			}
			if err := gif.EncodeAll(&out, anim); err != nil {
				return nil, errImage
			}
			return out.buf.Bytes(), nil
		}
		// A GIF's first image can cover only a portion of its canvas.
		canvas := image.NewNRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
		first := anim.Image[0]
		draw.Draw(canvas, first.Bounds(), first, first.Bounds().Min, draw.Src)
		src = canvas
	case "jpeg", "png":
		src, _, err = image.Decode(bytes.NewReader(data))
		if err != nil || src.Bounds() != image.Rect(0, 0, cfg.Width, cfg.Height) {
			return nil, errImage
		}
	default:
		return nil, errImage
	}
	if w != cfg.Width || h != cfg.Height {
		dst := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dst.Set(x, y, src.At(x*cfg.Width/w, y*cfg.Height/h))
			}
		}
		src = dst
	}
	switch format {
	case "gif":
		p := stillGIF(src)
		err = gif.EncodeAll(&out, &gif.GIF{Image: []*image.Paletted{p}, Delay: []int{0}})
	case "jpeg":
		dst := image.NewRGBA(src.Bounds())
		draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
		draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Over)
		err = jpeg.Encode(&out, dst, &jpeg.Options{Quality: 85})
	default:
		err = png.Encode(&out, src)
	}
	if err != nil {
		return nil, errImage
	}
	return out.buf.Bytes(), nil
}

// Quantize RGB to a 6x7x6 cube with a reserved transparent entry. Avoid
// scanning a 256-color palette per pixel on large true-color uploads.
func stillGIF(src image.Image) *image.Paletted {
	p := color.Palette{color.Transparent}
	for r := 0; r < 6; r++ {
		for g := 0; g < 7; g++ {
			for b := 0; b < 6; b++ {
				p = append(p, color.RGBA{R: uint8(r * 51), G: uint8(g * 255 / 6), B: uint8(b * 51), A: 255})
			}
		}
	}
	dst := image.NewPaletted(src.Bounds(), p)
	for y := 0; y < src.Bounds().Dy(); y++ {
		for x := 0; x < src.Bounds().Dx(); x++ {
			c := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			if c.A >= 128 {
				r, g, b := (int(c.R)*5+127)/255, (int(c.G)*6+127)/255, (int(c.B)*5+127)/255
				dst.SetColorIndex(x, y, uint8(1+r*42+g*6+b))
			}
		}
	}
	return dst
}

// Parse only the block layout before gif.DecodeAll allocates frames. Bound
// the full logical canvas per frame, even for small overlay rectangles.
func safeGIF(data []byte, w, h int) bool {
	if len(data) < 13 {
		return false
	}
	table := func(flags byte) int {
		if flags&0x80 == 0 {
			return 0
		}
		return 6 << int(flags&7)
	}
	frames := 0
	i := 13 + table(data[10])
	for i < len(data) {
		tag := data[i]
		i++
		switch tag {
		case 0x3b:
			return frames > 0
		case 0x21:
			if i+1 >= len(data) {
				return false
			}
			label := data[i]
			i++
			switch label {
			case 0xf9:
				if data[i] != 4 {
					return false
				}
			case 0xff:
				if data[i] != 11 && data[i] != 10 {
					return false
				}
			case 0xfe:
			default:
				return false
			}
		case 0x2c:
			frames++
			if frames > 240 || frames > 24000000/(w*h) || i+9 > len(data) {
				return false
			}
			field := func(j int) int { return int(binary.LittleEndian.Uint16(data[i+j:])) }
			if field(4) == 0 || field(6) == 0 || field(0)+field(4) > w || field(2)+field(6) > h {
				return false
			}
			i += 10 + table(data[i+8]) // descriptor, optional palette, LZW code size
		default:
			return false
		}
		for {
			if i >= len(data) {
				return false
			}
			n := int(data[i])
			i++
			if n == 0 {
				break
			}
			i += n
		}
	}
	return false
}

// Map each update rectangle onto one shared sampling grid so partial
// frames, transparency and disposal cover the same destination pixels.
func shrinkGIF(g *gif.GIF, w, h int) {
	ow, oh := g.Config.Width, g.Config.Height
	scale := func(p image.Point) image.Point { return image.Pt((p.X*w+ow-1)/ow, (p.Y*h+oh-1)/oh) }
	for i, src := range g.Image {
		b := image.Rectangle{Min: scale(src.Rect.Min), Max: scale(src.Rect.Max)}
		if b.Empty() {
			// No sampled pixel changed. Preserve the frame's delay without clearing
			// an unrelated pixel via disposal.
			g.Image[i] = image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.Transparent, color.Black})
			g.Disposal[i] = gif.DisposalNone
			continue
		}
		dst := image.NewPaletted(b, src.Palette)
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				dst.SetColorIndex(x, y, src.ColorIndexAt(x*ow/w, y*oh/h))
			}
		}
		g.Image[i] = dst
	}
	g.Config.Width, g.Config.Height = w, h
}
