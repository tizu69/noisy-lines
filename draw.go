package main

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
	Colors        []color.RGBA
	GradientSteps int
	Random        *rand.Rand
}

func Draw(o DrawOptions) (*image.RGBA, error) {
	levels := make([]uint8, o.Size*o.Size)
	ramp := createColorRamp(o.Colors, o.GradientSteps)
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
		for i := 0; i < o.Strokes*20; i++ {
			amount := 1
			if o.Random.Float64() >= 0.85 {
				amount = -1
			}
			plot(o.Random.Float64()*float64(o.Size), o.Random.Float64()*float64(o.Size), amount)
		}
	case LineModeScribble:
		for i := 0; i < o.Strokes; i++ {
			drawScribbleStroke(plot, o.Random, o.Size)
		}
	default:
		for i := 0; i < o.Strokes; i++ {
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
		output.SetRGBA(i%o.Size, i/o.Size, ramp[l])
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
	length := 5 + random.Intn(30)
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
	amplitude := 1 + random.Float64()*3
	phase := random.Float64() * 2 * math.Pi
	drift := 0.0

	for step := 0; step < length; step++ {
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
		for width := 0; width < thickness; width++ {
			plot(
				startX+dx*float64(step)+perpendicularX*(offset+float64(width)),
				startY+dy*float64(step)+perpendicularY*(offset+float64(width)),
				amount,
			)
		}
	}
}

func drawScribbleStroke(plot func(float64, float64, int), random *rand.Rand, size int) {
	x, y := random.Float64()*float64(size), random.Float64()*float64(size)
	angle := random.Float64() * 2 * math.Pi
	length := 10 + random.Intn(30)
	amount := 1
	if random.Float64() >= 0.85 {
		amount = -1
	}
	previousPixel := image.Point{}
	havePreviousPixel := false

	for step := 0; step < length; step++ {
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

func createColorRamp(colors []color.RGBA, steps int) []color.RGBA {
	if len(colors) == 1 {
		ramp := make([]color.RGBA, steps)
		for i := range ramp {
			ramp[i] = colors[0]
		}
		return ramp
	}
	if steps == 1 {
		return []color.RGBA{colors[0]}
	}

	ramp := make([]color.RGBA, steps)
	for i := range ramp {
		position := float64(i) / float64(steps-1) * float64(len(colors)-1)
		segment := min(int(position), len(colors)-2)
		amount := position - float64(segment)
		ramp[i] = mix(colors[segment], colors[segment+1], amount)
	}
	return ramp
}

func mix(first, second color.RGBA, amount float64) color.RGBA {
	mixChannel := func(a, b uint8) uint8 { return uint8(math.Round(float64(a) + float64(int(b)-int(a))*amount)) }
	return color.RGBA{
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
