package perception

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math/rand"
	"testing"
)

func TestReferenceVisible(t *testing.T) {
	ref := image.NewGray(image.Rect(0, 0, 80, 80))
	random := rand.New(rand.NewSource(1))
	for y := 0; y < 80; y += 8 {
		for x := 0; x < 80; x += 8 {
			shade := color.Gray{Y: uint8(30 + random.Intn(190))}
			draw.Draw(ref, image.Rect(x, y, x+8, y+8), image.NewUniform(shade), image.Point{}, draw.Src)
		}
	}
	encode := func(img image.Image) []byte {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	scene := image.NewGray(image.Rect(0, 0, 240, 360))
	draw.Draw(scene, scene.Bounds(), image.NewUniform(color.Gray{Y: 170}), image.Point{}, draw.Src)
	if ReferenceVisible(encode(ref), encode(scene)) {
		t.Fatal("matched without object")
	}
	draw.Draw(scene, image.Rect(72, 120, 152, 200), ref, image.Point{}, draw.Src)
	if !ReferenceVisible(encode(ref), encode(scene)) {
		t.Fatal("translated object was not recovered")
	}
	draw.Draw(scene, image.Rect(72, 120, 152, 164), image.NewUniform(color.Gray{Y: 170}), image.Point{}, draw.Src)
	if ReferenceVisible(encode(ref), encode(scene)) {
		t.Fatal("accepted a substantially occluded reference")
	}
}
