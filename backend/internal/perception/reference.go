package perception

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"math"
)

// ReferenceVisible searches for a textured reference patch at nearby scales.
// It is deliberately conservative. A weak match does not authorize visual guidance.
func ReferenceVisible(reference, frame []byte) bool {
	ref, err := decodeMatchJPEG(reference)
	if err != nil {
		return false
	}
	scene, err := decodeMatchJPEG(frame)
	if err != nil {
		return false
	}

	const grid = 10
	template := samplePatch(ref, ref.Bounds(), grid)
	mean, energy := patchStats(template)
	if energy < 36*grid*grid {
		return false
	}

	bounds := scene.Bounds()
	base := min(bounds.Dx(), bounds.Dy()) / 3
	for _, percent := range []int{100, 90, 110, 80, 125, 70, 145, 60, 170, 50, 200} {
		size := base * percent / 100
		step := max(1, size/20)
		for y := bounds.Min.Y; y+size <= bounds.Max.Y; y += step {
			for x := bounds.Min.X; x+size <= bounds.Max.X; x += step {
				values := samplePatch(scene, image.Rect(x, y, x+size, y+size), grid)
				otherMean, otherEnergy := patchStats(values)
				if otherEnergy < 36*grid*grid {
					continue
				}
				var covariance float64
				for i, value := range template {
					covariance += (value - mean) * (values[i] - otherMean)
				}
				if covariance/math.Sqrt(energy*otherEnergy) >= 0.88 {
					return true
				}
			}
		}
	}
	return false
}

func decodeMatchJPEG(data []byte) (image.Image, error) {
	config, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if config.Width > 1920 || config.Height > 1920 || min(config.Width, config.Height) < 30 {
		return nil, errors.New("unsupported reference matching dimensions")
	}
	return jpeg.Decode(bytes.NewReader(data))
}

func samplePatch(img image.Image, rect image.Rectangle, grid int) []float64 {
	values := make([]float64, 0, grid*grid)
	for y := 0; y < grid; y++ {
		for x := 0; x < grid; x++ {
			var sum float64
			for _, offsetY := range []int{1, 3} {
				for _, offsetX := range []int{1, 3} {
					px := rect.Min.X + (4*x+offsetX)*rect.Dx()/(4*grid)
					py := rect.Min.Y + (4*y+offsetY)*rect.Dy()/(4*grid)
					sum += float64(color.GrayModel.Convert(img.At(px, py)).(color.Gray).Y)
				}
			}
			values = append(values, sum/4)
		}
	}
	return values
}

func patchStats(samples []float64) (float64, float64) {
	var mean, squares float64
	for _, value := range samples {
		mean += value
		squares += value * value
	}
	mean /= float64(len(samples))
	return mean, squares - mean*mean*float64(len(samples))
}
