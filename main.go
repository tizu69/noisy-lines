package main

import (
	"bytes"
	"flag"
	"image"
	"image/png"
	"log"
	"math/rand"
	"os"

	"g.tizu.dev/noisy-lines/noisylines"
	"github.com/dolmen-go/kittyimg"
	"golang.org/x/image/draw"
)

func main() {
	o := flag.String("o", "./noisy-lines.png", "Output file")
	size := flag.Int("size", 32, "Size of the resulting image")
	strokes := flag.Int("strokes", 100, "Number of strokes")
	mode := flag.String("mode", string(noisylines.LineModeLines), "Mode (lines, curves, hatch, scribble, noise)")
	angle := flag.Float64("angle", 0, "Angle of lines in degrees")
	gradientSteps := flag.Int("gradient-steps", 5, "Number of steps in the gradient")
	seed := flag.Int("seed", 0, "Seed for the random number generator (0 = random)")
	flag.Parse()

	colors := flag.Args()
	if len(colors) == 0 {
		colors = []string{"#6c6c6c", "#474747"}
	}
	if *seed == 0 {
		*seed = rand.Int()
	}
	if *size < 1 {
		log.Fatal("Size must be at least 1")
	}
	if *strokes < 0 {
		log.Fatal("Strokes must be at least 0")
	}
	if !noisylines.LineMode(*mode).Valid() {
		log.Fatal("Invalid mode, must be one of: lines, curves, hatch, scribble, noise")
	}
	if *gradientSteps < 1 {
		log.Fatal("Gradient steps must be at least 1")
	}

	parsedColors := make([]noisylines.Color, len(colors))
	var err error
	for i, c := range colors {
		if err := parsedColors[i].UnmarshalText([]byte(c)); err != nil {
			log.Fatalf("Invalid color: %v", err)
		}
	}

	options := noisylines.DrawOptions{
		Size:          *size,
		Strokes:       *strokes,
		Mode:          noisylines.LineMode(*mode),
		Angle:         *angle,
		Colors:        parsedColors,
		GradientSteps: *gradientSteps,
		Random:        rand.New(rand.NewSource(int64(*seed))),
	}

	img, err := noisylines.Draw(options)
	if err != nil {
		log.Fatal(err)
	}

	buf := &bytes.Buffer{}
	if err := png.Encode(buf, img); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*o, buf.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}

	renderPreview(*size, img)
}

func renderPreview(size int, img image.Image) {
	const targetTile = 320 // preview tile size in px; 32px image => 10x upscale
	scale := targetTile / size
	tile := size * scale
	var scaler draw.Scaler = draw.NearestNeighbor
	if scale == 0 {
		tile = targetTile
		scaler = draw.CatmullRom
	}
	gap := max(1, tile/10)

	preview := image.NewRGBA(image.Rect(0, 0, tile*6+gap, tile*3))
	scaler.Scale(preview, image.Rect(0, 0, tile*3, tile*3), img, img.Bounds(), draw.Over, nil)
	for x := range 3 {
		for y := range 3 {
			startX := tile*3 + gap + tile*x
			startY := tile * y
			scaler.Scale(preview, image.Rect(startX, startY, startX+tile, startY+tile),
				img, img.Bounds(), draw.Over, nil)
		}
	}
	kittyimg.Fprintln(os.Stdout, preview)
}
