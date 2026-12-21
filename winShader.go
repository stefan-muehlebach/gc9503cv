package main

import (
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"sync"
	"time"

	"github.com/stefan-muehlebach/gc9503cv/geom"
	"github.com/stefan-muehlebach/gg"
	"github.com/stefan-muehlebach/gg/colors"
)

const (
	PaletteChangePeriod = 3 * time.Second
)

type ShaderWin struct {
	windowEmbed
	img              *image.RGBA
	pal              colors.Palette
	palNames         []string
	palMap           map[string]colors.Palette
	palIdx           int
	dPix, xMin, yMax float64
	t0, t1           time.Time
	t                float64
}

func NewShaderWindow(bounds geom.Rectangle[int]) *ShaderWin {
	var err error

	a := &ShaderWin{}

	a.bounds = bounds
	a.gc = gg.NewContext(a.bounds.Dx(), a.bounds.Dy())
	a.img = image.NewRGBA(bounds.ToInt())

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

func (a *ShaderWin) Image() *image.RGBA {
	return a.img
}

func (a *ShaderWin) Init() {
	a.palIdx = 0
	a.pal = a.palMap[a.palNames[a.palIdx]]
	a.t0 = time.Now()
	a.t1 = time.Now().Add(PaletteChangePeriod)
}

func (a *ShaderWin) Update(t time.Time) {
	a.t = t.Sub(a.t0).Seconds()
	if t.After(a.t1) {
		a.palIdx = (a.palIdx + 1) % len(a.palNames)
		a.pal = a.palMap[a.palNames[a.palIdx]]
		a.t1 = t.Add(PaletteChangePeriod)
	}
}

func (a *ShaderWin) Refresh() {
	var wg sync.WaitGroup

	wg.Go(func() { a.refreshRange(0, a.Bounds().Dy()/3) })
	wg.Go(func() { a.refreshRange(a.Bounds().Dy()/3, 2*a.Bounds().Dy()/3) })
	wg.Go(func() { a.refreshRange(2*a.Bounds().Dy()/3, a.Bounds().Dy()) })
	wg.Wait()
}

func (a *ShaderWin) refreshRange(minRow, maxRow int) {
	y := a.yMax - float64(minRow)*a.dPix
	for row := minRow; row < maxRow; row++ {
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
	v1 := f1(t, x, y, 5.5)           // old param: 1.2
	v2 := f2(t, x, y, 3.2, 6.5, 3.0) // old param: 1.6, 3.0, 1.5
	v3 := f3(t, x, y, 6.0, 6.0)      // old param: 5.0, 5.0
	v := (v1+v2+v3)/6.0 + 0.5        // Result must be in [0,1]
	return v
}

func f1(t, x, y, p1 float64) float64 {
	return mySin(x*p1 + t)
}

func f2(t, x, y, p1, p2, p3 float64) float64 {
	return mySin(p1*(x*mySin(t/p2)+y*myCos(t/p3)) + t)
}

func f3(t, x, y, p1, p2 float64) float64 {
	cx := 0.125*x + 0.5*mySin(t/p1)
	cy := 0.125*y + 0.5*myCos(t/p2)
	return mySin(math.Sqrt(100.0*(cx*cx+cy*cy)+1.0) + t)
}

const (
	tableLen = 2048
	fact     = 2 * math.Pi / float64(tableLen)
)

var (
	sinTable [tableLen]float64
	cosTable [tableLen]float64
)

func init() {
	for i := range tableLen {
		t := float64(i) * fact
		sinTable[i] = math.Sin(t)
		cosTable[i] = math.Cos(t)
	}
}

//go:inline
func mySin(a float64) float64 {
	var sign float64

	if a < 0.0 {
		a = -a
		sign = -1.0
	} else {
		sign = +1.0
	}
	i := int(a/fact) % tableLen
	return sign * sinTable[i]
}

//go:inline
func myCos(a float64) float64 {
	if a < 0.0 {
		a = -a
	}
	i := int(a/fact) % tableLen
	return cosTable[i]
}
