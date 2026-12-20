package main

import (
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"time"

	"github.com/stefan-muehlebach/gc9503cv/geom"
	"github.com/stefan-muehlebach/gg"
	"github.com/stefan-muehlebach/gg/colors"
)

type ShaderWin struct {
	windowEmbed
	img              *image.RGBA
	pal              colors.Palette
	palNames         []string
	palMap           map[string]colors.Palette
	palIdx           int
	dPix, xMin, yMax float64
	t0               time.Time
	t                float64
}

func NewShaderWindow(bounds geom.Rectangle[int]) *ShaderWin {
	var err error

	a := &ShaderWin{}

	a.bounds = bounds
	a.gc = gg.NewContext(a.bounds.Dx(), a.bounds.Dy())
	a.img = a.Image()

	a.dPix = 2.0 / float64(max(a.bounds.Dx(), a.bounds.Dy())-1)
	ratio := float64(a.bounds.Dx()) / float64(a.bounds.Dy())
	if ratio > 1.0 {
		a.xMin = -1.0
		a.yMax = ratio * 1.0
	} else if ratio < 1.0 {
		a.xMin = ratio * -1.0
		a.yMax = 1.0
	} else {
		a.xMin = -1.0
		a.yMax = 1.0
	}

	fh, err := os.Open("palettes.json")
	if err != nil {
		log.Fatalf("couldn't open palette file: %v", err)
	}
	defer fh.Close()
	a.palNames, a.palMap, err = colors.ReadPaletteData(fh)

	return a
}

func (a *ShaderWin) Init() {
	a.palIdx = 0
	a.pal = a.palMap[a.palNames[a.palIdx]]
	a.t0 = time.Now()
}

func (a *ShaderWin) Update(t time.Time) {
	a.t = time.Since(a.t0).Seconds()
}

func (a *ShaderWin) Refresh() {
	y := a.yMax
	for row := range a.Bounds().Dy() {
		x := a.xMin
		for col := range a.Bounds().Dx() {
			val := PlasmaShaderFunc(a.t, x, y)
			c := a.pal.Color(val)
			a.img.SetRGBA(col, row, color.RGBA{c.R, c.G, c.B, 0xff})
			x += a.dPix
		}
		y -= a.dPix
	}
}

func PlasmaShaderFunc(t, x, y float64) float64 {
	v1 := f1(t, x, y, 5.0)           // old param: 1.2
	v2 := f2(t, x, y, 6.0, 2.0, 3.0) // old param: 1.6, 3.0, 1.5
	v3 := f3(t, x, y, 5.0, 5.0)      // old param: 5.0, 5.0
	v := (v1+v2+v3)/6.0 + 0.5
	return v
}

func f1(t, x, y, p1 float64) float64 {
	return math.Sin(x*p1 + t)
}

func f2(t, x, y, p1, p2, p3 float64) float64 {
	return math.Sin(p1*(x*math.Sin(t/p2)+y*math.Cos(t/p3)) + t)
}

func f3(t, x, y, p1, p2 float64) float64 {
	cx := 0.125*x + 0.5*math.Sin(t/p1)
	cy := 0.125*y + 0.5*math.Cos(t/p2)
	return math.Sin(math.Sqrt(100.0*(cx*cx+cy*cy)+1.0) + t)
}
