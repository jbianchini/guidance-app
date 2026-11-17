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

	template := samplePatch(ref, ref.Bounds(), referenceGrid)
	_, _, found := matchReference(template, scene, image.Rectangle{}, 0.88)
	return found
}

const referenceGrid = 10

func matchReference(template []float64, scene image.Image, previous image.Rectangle, threshold float64) (image.Rectangle, []float64, bool) {
	mean, energy := patchStats(template)
	if energy < 36*referenceGrid*referenceGrid {
		return image.Rectangle{}, nil, false
	}
	bounds := scene.Bounds()
	base := min(bounds.Dx(), bounds.Dy()) / 3
	scales := []int{100, 90, 110, 80, 125, 70, 145, 60, 170, 50, 200}
	if !previous.Empty() {
		base = previous.Dx()
		scales = []int{100, 90, 110}
	}
	var bestRect image.Rectangle
	var bestPatch []float64
	best := threshold
	for _, percent := range scales {
		size := base * percent / 100
		step := max(1, size/20)
		search := bounds
		if !previous.Empty() {
			padding := base / 4
			search = previous.Inset(-padding).Intersect(bounds)
		}
		for y := search.Min.Y; y+size <= search.Max.Y; y += step {
			for x := search.Min.X; x+size <= search.Max.X; x += step {
				rect := image.Rect(x, y, x+size, y+size)
				values := samplePatch(scene, rect, referenceGrid)
				score := patchSimilarity(template, mean, energy, values)
				if score >= best {
					best, bestRect, bestPatch = score, rect, values
					if score >= 0.995 {
						return bestRect, bestPatch, true
					}
				}
			}
		}
	}
	return bestRect, bestPatch, !bestRect.Empty()
}

func patchSimilarity(template []float64, mean, energy float64, candidate []float64) float64 {
	otherMean, otherEnergy := patchStats(candidate)
	if energy < 36*referenceGrid*referenceGrid || otherEnergy < 36*referenceGrid*referenceGrid {
		return 0
	}
	var covariance float64
	for i, value := range template {
		covariance += (value - mean) * (candidate[i] - otherMean)
	}
	return covariance / math.Sqrt(energy*otherEnergy)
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
					switch pixels := img.(type) {
					case *image.YCbCr:
						sum += float64(pixels.Y[pixels.YOffset(px, py)])
					case *image.Gray:
						sum += float64(pixels.GrayAt(px, py).Y)
					default:
						sum += float64(color.GrayModel.Convert(img.At(px, py)).(color.Gray).Y)
					}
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
