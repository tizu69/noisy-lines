package noisylines

import (
	"image"
	"image/color"
	"math"
	"math/rand"
)

type LineMode string

const (
	LineModeLines    LineMode = "lines"
	LineModeCurves   LineMode = "curves"
	LineModeHatch    LineMode = "hatch"
	LineModeScribble LineMode = "scribble"
	LineModeNoise    LineMode = "noise"
)

func (l LineMode) Valid() bool {
	switch l {
	case LineModeLines, LineModeCurves, LineModeHatch, LineModeScribble, LineModeNoise:
		return true
	default:
		return false
	}
}

type DrawOptions struct {
	Size          int
	Strokes       int
	Mode          LineMode
	Angle         float64
	Colors        []Color
	GradientSteps int
	Random        *rand.Rand
}

const referenceSize = 32

func effectiveStrokes(strokes, size int, mode LineMode) int {
	ratio := float64(size) / referenceSize
	if mode == LineModeNoise {
		ratio *= ratio // scale with area to preserve density
	}
	return max(0, int(math.Round(float64(strokes)*ratio)))
}

func Draw(o DrawOptions) (*image.RGBA, error) {
	o.Colors = deriveColors(o)
	levels := make([]uint8, o.Size*o.Size)
	ramp := createColorRamp(o.Colors, o.GradientSteps)
	strokes := effectiveStrokes(o.Strokes, o.Size, o.Mode)
	angle := o.Angle * math.Pi / 180
	dx, dy := math.Cos(angle), math.Sin(angle)

	plot := func(x, y float64, amount int) {
		column := wrap(int(math.Round(x)), o.Size)
		row := wrap(int(math.Round(y)), o.Size)
		index := row*o.Size + column
		levels[index] = uint8(clamp(int(levels[index])+amount, 0, o.GradientSteps-1))
	}
	drawStroke := func(strokeDX, strokeDY float64, curved bool) {
		drawLineStroke(plot, o.Random, o.Size, strokeDX, strokeDY, curved)
	}

	switch o.Mode {
	case LineModeNoise:
		for range strokes * 20 {
			amount := 1
			if o.Random.Float64() >= 0.85 {
				amount = -1
			}
			plot(o.Random.Float64()*float64(o.Size), o.Random.Float64()*float64(o.Size), amount)
		}
	case LineModeScribble:
		for range strokes {
			drawScribbleStroke(plot, o.Random, o.Size)
		}
	default:
		for i := range strokes {
			switch {
			case o.Mode == LineModeCurves:
				drawStroke(dx, dy, true)
			case o.Mode == LineModeHatch && i%2 == 1:
				drawStroke(-dy, dx, false)
			default:
				drawStroke(dx, dy, false)
			}
		}
	}

	output := image.NewRGBA(image.Rect(0, 0, o.Size, o.Size))
	for i, l := range levels {
		output.SetRGBA(i%o.Size, i/o.Size, color.RGBA{
			R: ramp[l].R, G: ramp[l].G, B: ramp[l].B, A: ramp[l].A,
		})
	}
	return output, nil
}

func drawLineStroke(
	plot func(float64, float64, int),
	random *rand.Rand,
	size int,
	dx, dy float64,
	curved bool,
) {
	scale := float64(size) / referenceSize
	perpendicularX, perpendicularY := -dy, dx
	lane := random.Float64() * float64(size)
	start := random.Float64() * float64(size)
	startX := perpendicularX*lane + dx*start
	startY := perpendicularY*lane + dy*start
	fullSweepChance := 0.2
	if curved {
		fullSweepChance = 0.4
	}
	isFullSweep := random.Float64() < fullSweepChance
	length := int(math.Round(float64(5+random.Intn(30)) * scale))
	length = max(1, length)
	if isFullSweep {
		length = size
	}
	thickness := 1
	if random.Float64() >= 0.6 {
		thickness = 2
	}
	amount := 1
	if random.Float64() >= 0.85 {
		amount = -1
	}
	frequency := 2 * math.Pi * float64(1+random.Intn(3)) / float64(size)
	amplitude := (1 + random.Float64()*3) * scale
	phase := random.Float64() * 2 * math.Pi
	drift := 0.0

	for step := range length {
		if !curved && !isFullSweep && random.Float64() < 0.07 {
			if random.Float64() < 0.5 {
				drift--
			} else {
				drift++
			}
		}
		offset := drift
		if curved {
			offset = math.Round(amplitude * math.Sin(phase+frequency*float64(step)))
		}
		if shouldSkip(random, step, length) {
			continue
		}
		for width := range thickness {
			plot(
				startX+dx*float64(step)+perpendicularX*(offset+float64(width)),
				startY+dy*float64(step)+perpendicularY*(offset+float64(width)),
				amount,
			)
		}
	}
}

func drawScribbleStroke(plot func(float64, float64, int), random *rand.Rand, size int) {
	scale := float64(size) / referenceSize
	x, y := random.Float64()*float64(size), random.Float64()*float64(size)
	angle := random.Float64() * 2 * math.Pi
	length := int(math.Round(float64(10+random.Intn(30)) * scale))
	length = max(1, length)
	amount := 1
	if random.Float64() >= 0.85 {
		amount = -1
	}
	previousPixel := image.Point{}
	havePreviousPixel := false

	for step := range length {
		angle += (random.Float64() - 0.5) * 1.1
		x += math.Cos(angle)
		y += math.Sin(angle)
		pixel := image.Point{X: int(math.Round(x)), Y: int(math.Round(y))}
		if (havePreviousPixel && pixel == previousPixel) || shouldSkip(random, step, length) {
			continue
		}
		previousPixel = pixel
		havePreviousPixel = true
		plot(x, y, amount)
	}
}

func shouldSkip(random *rand.Rand, step, length int) bool {
	return random.Float64() < 0.08+0.45*float64(step)/float64(length)
}

func createColorRamp(colors []Color, steps int) []Color {
	if len(colors) == 1 {
		ramp := make([]Color, steps)
		for i := range ramp {
			ramp[i] = colors[0]
		}
		return ramp
	}
	if steps == 1 {
		return []Color{colors[0]}
	}

	ramp := make([]Color, steps)
	for i := range ramp {
		position := float64(i) / float64(steps-1) * float64(len(colors)-1)
		segment := min(int(position), len(colors)-2)
		amount := position - float64(segment)
		ramp[i] = mix(colors[segment], colors[segment+1], amount)
	}
	return ramp
}

func mix(first, second Color, amount float64) Color {
	mixChannel := func(a, b uint8) uint8 { return uint8(math.Round(float64(a) + float64(int(b)-int(a))*amount)) }
	return Color{
		R: mixChannel(first.R, second.R),
		G: mixChannel(first.G, second.G),
		B: mixChannel(first.B, second.B),
		A: 255,
	}
}

func wrap(value, size int) int {
	value %= size
	if value < 0 {
		value += size
	}
	return value
}

func clamp(value, minimum, maximum int) int {
	return max(minimum, min(maximum, value))
}

func deriveColors(o DrawOptions) []Color {
	switch l := len(o.Colors); l {
	case 0:
		return []Color{{R: 0, G: 0, B: 0, A: 255}, {R: 255, G: 255, B: 255, A: 255}}
	case 1:
		first := o.Colors[0]
		brightness := (0.299*float64(first.R) + 0.587*float64(first.G) + 0.114*float64(first.B)) / 255.0
		if brightness > 0.5 {
			return []Color{first, {
				R: uint8(float64(first.R) * 0.8),
				G: uint8(float64(first.G) * 0.8),
				B: uint8(float64(first.B) * 0.8), A: 255,
			}}
		}
		return []Color{first, {
			R: uint8(float64(first.R) * 1.2),
			G: uint8(float64(first.G) * 1.2),
			B: uint8(float64(first.B) * 1.2), A: 255,
		}}

	default:
		return o.Colors
	}
}
