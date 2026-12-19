package main

import (
	"image"
	"image/draw"
	"log"
	"math/rand/v2"
	"time"

	"github.com/stefan-muehlebach/gc9503cv/geom"
	"github.com/stefan-muehlebach/gg"
	"github.com/stefan-muehlebach/gg/colors"
)

type ShuffleWin struct {
	windowEmbed
	size          image.Rectangle
	img           *image.RGBA
	fg            image.Image
	originList    []image.Point
	idxList       []int
	sz            image.Rectangle
	orig          image.Point
	t0            time.Time
	firstWait, dt time.Duration
}

func NewShuffleWindow(bounds geom.Rectangle[int]) *ShuffleWin {
	var err error

	a := &ShuffleWin{}
	a.bounds = bounds
	a.size = image.Rectangle{Max: bounds.Size().ToInt()}
	a.gc = gg.NewContext(a.bounds.Dx(), a.bounds.Dy())
	a.img = a.gc.Image().(*image.RGBA)
	a.fg, err = gg.LoadPNG("images/12_TwoWord.png")
	if err != nil {
		log.Fatal(err)
	}
	a.sz = image.Rect(0, 0, 80, 80)
	a.orig = image.Point{}
	nCols := a.size.Dx() / (a.sz.Dx() + 5)
	nRows := a.size.Dy() / (a.sz.Dy() + 5)

	a.originList = make([]image.Point, nCols*nRows)
	a.idxList = make([]int, len(a.originList))

	xPad := (a.size.Dx() - nCols*a.sz.Dx()) / (nCols - 1)
	yPad := (a.size.Dy() - nRows*a.sz.Dy()) / (nRows - 1)
	pad := min(xPad, yPad)
	p0 := image.Point{xPad - pad, yPad - pad}
	dx := image.Point{a.sz.Dx() + pad, 0}
	dy := image.Point{0, a.sz.Dy() + pad}

	for i, _ := range a.originList {
		col := i % nCols
		row := i / nCols
		a.originList[i] = p0.Add(dx.Mul(col)).Add(dy.Mul(row))
	}
	a.firstWait = 2 * time.Second

	a.Root = NewGroup()
	a.Root.SetSize(bounds.ToFloat().Size())

	a.Root.SetOnClick(func(ev InputEvent) {
		switch ev.Button {
		case LeftButton:
			a.t0 = time.Now()
			a.dt = 30 * time.Millisecond
		case RightButton:
			a.dt = time.Hour
			for i, _ := range a.idxList {
				a.idxList[i] = i
			}
		}
	})

	return a
}

func (a *ShuffleWin) Init() {
	for i, _ := range a.idxList {
		a.idxList[i] = i
	}
	a.t0 = time.Now()
	a.dt = 0
}

func (a *ShuffleWin) Update(t time.Time) {
	if a.dt == 0 {
		if time.Since(a.t0) > a.firstWait {
			a.t0 = time.Now()
			a.dt = 30 * time.Millisecond
		} else {
			return
		}
	}
	if time.Since(a.t0) > a.dt {
		rand.Shuffle(len(a.idxList), func(i, j int) {
			a.idxList[i], a.idxList[j] = a.idxList[j], a.idxList[i]
		})
		a.dt = 6 * a.dt / 5
		a.t0 = time.Now()
	}
}

func (a *ShuffleWin) Refresh() {
	a.gc.Clear(colors.DimGray.Dark(0.6))
	for i := range a.idxList {
		srcPt := a.originList[i]
		dstPt := a.originList[a.idxList[i]]
		draw.Draw(a.img, a.sz.Add(dstPt).Add(a.orig), a.fg,
			srcPt, draw.Over)
	}
}
