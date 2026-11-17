package perception

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math/rand"
	"testing"
	"time"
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

func TestReferenceTrackerLearnsAndRecoversView(t *testing.T) {
	random := rand.New(rand.NewSource(12))
	var front, top [100]float64
	for i := range front {
		front[i], top[i] = random.Float64(), random.Float64()
	}
	encodeView := func(mix float64, present bool) []byte {
		scene := image.NewGray(image.Rect(0, 0, 240, 360))
		draw.Draw(scene, scene.Bounds(), image.NewUniform(color.Gray{Y: 128}), image.Point{}, draw.Src)
		if present {
			for i := range front {
				x, y := 80+i%10*8, 140+i/10*8
				shade := uint8(48 + 160*((1-mix)*front[i]+mix*top[i]))
				draw.Draw(scene, image.Rect(x, y, x+8, y+8), image.NewUniform(color.Gray{Y: shade}), image.Point{}, draw.Src)
			}
		}
		var encoded bytes.Buffer
		if err := jpeg.Encode(&encoded, scene, nil); err != nil {
			t.Fatal(err)
		}
		return encoded.Bytes()
	}

	frontScene := encodeView(0, true)
	img, err := decodeMatchJPEG(frontScene)
	if err != nil {
		t.Fatal(err)
	}
	var reference bytes.Buffer
	if err := jpeg.Encode(&reference, img.(*image.Gray).SubImage(image.Rect(80, 140, 160, 220)), nil); err != nil {
		t.Fatal(err)
	}
	seed := reference.Bytes()
	now := time.Now()
	var tracker ReferenceTracker
	lastView := encodeView(1, true)
	if visible, _ := tracker.Observe(seed, lastView, now); visible {
		t.Fatal("recognized the novel view before learning")
	}
	for i := 0; i <= 10; i++ {
		now = now.Add(time.Second)
		if visible, _ := tracker.Observe(seed, encodeView(float64(i)/10, true), now); !visible {
			t.Fatalf("lost continuous tracking at frame %d", i)
		}
	}
	now = now.Add(time.Second)
	if visible, learned := tracker.Observe(seed, encodeView(0, false), now); visible || learned == 0 {
		t.Fatalf("after removal: visible=%v learned=%d", visible, learned)
	}
	if visible, _ := tracker.Observe(seed, lastView, now.Add(time.Second)); !visible {
		t.Fatal("failed to recover the learned view")
	}
}
