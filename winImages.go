package main

import (
	"image"
	"image/draw"
	"log"
	"path/filepath"
	"time"

	"github.com/stefan-muehlebach/gc9503cv/geom"
	"github.com/stefan-muehlebach/gg"
)

var (
	ImageDir      = "images"
	ImageFileList = []string{
		"00_Fish.png",
		"01_Flowers.png",
		"02_Reef.png",
		"04_Hoehenweg.png",
		"05_Wimmelbild.png",
		"06_ColorSplash.png",
		"06_Colornova.png",
		"07_SeeuferA.png",
		"08_SeeuferB.png",
		"12_TwoWord.png",
		"13_TwoWordEmpty.png",
	}
	ImageShowDuration = 3 * time.Second
	ImageFadeDuration = 3 * time.Second

	Idle byte = 0
	Show byte = 1
	Fade byte = 2
)

//----------------------------------------------------------------------------

type ImageWin struct {
	windowEmbed
	img             *image.RGBA
	images          []image.Image
	curIdx, nextIdx int
	t0              time.Time
	state           byte
}

func NewImageWindow(bounds geom.Rectangle[int]) *ImageWin {
	a := &ImageWin{}
	a.bounds = bounds
	a.gc = gg.NewContext(a.bounds.Dx(), a.bounds.Dy())
	a.img = a.gc.Image().(*image.RGBA)
	a.images = make([]image.Image, 0)
	for _, fileName := range ImageFileList {
		png, err := gg.LoadPNG(filepath.Join(ImageDir, fileName))
		if err != nil {
			log.Fatalf("Couldn't load %s: %v", fileName, err)
		}
		a.images = append(a.images, png)
	}

	a.Root = NewGroup()
	a.Root.SetSize(bounds.ToFloat().Size())

	return a
}

func (a *ImageWin) Init() {
	a.curIdx = -1
	a.nextIdx = 0
	a.t0 = time.Now()
	a.state = Show
}

func (a *ImageWin) Update(t time.Time) {
	switch a.state {
	case Idle:

	case Show:
		if time.Since(a.t0) > ImageShowDuration {
			a.nextIdx = (a.nextIdx + 1) % len(a.images)
			a.t0 = time.Now()
			a.state = Fade
		}
	case Fade:
		if a.nextIdx+1 < len(a.images) {
			a.nextIdx++
			a.t0 = time.Now()
			a.state = Show
		} else {
			a.state = Idle
		}
	}
}

func (a *ImageWin) Refresh() {
	if a.curIdx != a.nextIdx {
		a.curIdx = a.nextIdx
		draw.Draw(a.img, a.images[a.curIdx].Bounds(), a.images[a.curIdx], image.Point{}, draw.Over)
	}
}
