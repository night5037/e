package main

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"slices"
	"testing"
)

func TestStillNormalization(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 8, 4))
	src.Set(2, 0, color.White)
	var raw bytes.Buffer
	if err := png.Encode(&raw, src); err != nil {
		t.Fatal(err)
	}
	raw.WriteString("private trailing metadata")
	for _, target := range []string{"png", "gif", "jpeg"} {
		out, err := normalize(raw.Bytes(), target, 4)
		if err != nil || bytes.Contains(out, []byte("metadata")) {
			t.Fatal(target, err)
		}
		img, kind, err := image.Decode(bytes.NewReader(out))
		if err != nil || kind != target || img.Bounds() != image.Rect(0, 0, 4, 2) {
			t.Fatal(target, kind, err)
		}
		_, _, _, a := img.At(0, 0).RGBA()
		_, _, _, b := img.At(1, 0).RGBA()
		if target != "jpeg" && (a != 0 || b != 65535) {
			t.Fatal("alpha", target, a, b)
		}
		if _, err := normalize(out, "", 0); err != nil {
			t.Fatal("re-read", target, err)
		}
	}
	for _, bad := range []struct {
		format string
		size   int
	}{{"webp", 1}, {"", -1}, {"", 8193}} {
		if _, err := normalize(raw.Bytes(), bad.format, bad.size); err == nil {
			t.Fatal(bad)
		}
	}
	if _, err := normalize(raw.Bytes()[:32], "", 0); err == nil {
		t.Fatal("truncated PNG")
	}
}
func TestAnimationNormalization(t *testing.T) {
	p := color.Palette{color.Transparent, color.White}
	a := image.NewPaletted(image.Rect(0, 0, 8, 4), p)
	b := image.NewPaletted(image.Rect(1, 0, 5, 4), p)
	b.SetColorIndex(2, 0, 1)
	anim := gif.GIF{Config: image.Config{Width: 8, Height: 4, ColorModel: p}, Image: []*image.Paletted{a, b}, Delay: []int{12, 17}, LoopCount: 3, Disposal: []byte{gif.DisposalBackground, gif.DisposalPrevious}}
	var raw bytes.Buffer
	if err := gif.EncodeAll(&raw, &anim); err != nil {
		t.Fatal(err)
	}
	data := append([]byte{}, raw.Bytes()[:raw.Len()-1]...)
	data = append(data, []byte("\x21\xfe\x06secret\x00\x3b")...)
	out, err := normalize(data, "", 4)
	if err != nil || bytes.Contains(out, []byte("secret")) {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(out))
	if err != nil || len(g.Image) != 2 || g.LoopCount != 3 || !slices.Equal(g.Delay, anim.Delay) || !slices.Equal(g.Disposal, anim.Disposal) {
		t.Fatal("animation", err)
	}
	if g.Config.Width != 4 || g.Config.Height != 2 || g.Image[1].Rect != image.Rect(1, 0, 3, 2) || g.Image[1].ColorIndexAt(1, 0) != 1 {
		t.Fatal("partial frame position")
	}
	for i := range data {
		if _, err := normalize(data[:i], "", 0); err == nil {
			t.Fatalf("accepted truncated GIF at %d", i)
		}
	}
	if safeGIF(data, 4000, 3001) {
		t.Fatal("cumulative pixel cap")
	}
	flat, err := normalize(data, "png", 4)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(flat)); err != nil {
		t.Fatal(err)
	}
}
func TestGIFFrameBudget(t *testing.T) {
	g := gif.GIF{}
	for range 241 {
		g.Image = append(g.Image, image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.White, color.Black}))
		g.Delay = append(g.Delay, 1)
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, &g); err != nil {
		t.Fatal(err)
	}
	if _, err := normalize(b.Bytes(), "", 0); err == nil {
		t.Fatal("241-frame GIF accepted")
	}
}
