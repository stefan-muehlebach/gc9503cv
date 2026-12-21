//go:build !v2

package main

import (
	"image"
	"image/draw"
	"log"
	"math"
	"sync"
	"time"

	"golang.org/x/image/math/fixed"

	"github.com/stefan-muehlebach/gc9503cv/geom"
	"github.com/stefan-muehlebach/gc9503cv/props"
	"github.com/stefan-muehlebach/gg"
	"github.com/stefan-muehlebach/gg/colors"
)

//-----------------------------------------------------------------------------

type Node interface {
	EventHandler
	Wrappee() *nodeEmbed
	Bounds() Rectangle
	Rect() Rectangle
	Pos() Point
	SetPos(pos Point)
	MinSize() Point
	SetMinSize(size Point)
	Size() Point
	SetSize(size Point)
	FindTarget(pt Point) (Node, Point)
	IsVisible() bool
	Update(t time.Time)
	Draw(gc *gg.Context)
	OnInputEvent(ev InputEvent)
}

//-----------------------------------------------------------------------------

type nodeEmbed struct {
	eventHandlerEmbed
	props.PropertyEmbed
	wrapper        Node
	parent         *containerEmbed
	pos, posOffset Point
	size, minSize  Point
	isHidden       bool
	isDisabled     bool
}

func (n *nodeEmbed) Init(node Node) {
	n.wrapper = node
}

func (n *nodeEmbed) Wrappee() *nodeEmbed {
	return n
}

func (n *nodeEmbed) Bounds() Rectangle {
	p1 := n.pos.Sub(n.posOffset)
	p2 := p1.Add(n.Size())
	return Rectangle{Min: p1, Max: p2}
}

func (n *nodeEmbed) Rect() Rectangle {
	return Rectangle{Max: n.Size()}
}

func (n *nodeEmbed) Pos() Point {
	return n.pos
}

func (n *nodeEmbed) SetPos(pos Point) {
	n.pos = pos
}

func (n *nodeEmbed) SetPosOffset(off Point) {
	n.posOffset = off
}

func (n *nodeEmbed) MinSize() Point {
	return n.minSize
}

func (n *nodeEmbed) SetMinSize(size Point) {
	n.minSize = size
}

func (n *nodeEmbed) Size() Point {
	return n.size.Max(n.wrapper.MinSize())
}

func (n *nodeEmbed) SetSize(size Point) {
	n.size = size
}

func (n *nodeEmbed) FindTarget(pt Point) (Node, Point) {
	if pt.In(n.Bounds()) {
		return n.wrapper, pt
	} else {
		return nil, Point{}
	}
}

func (n *nodeEmbed) IsVisible() bool {
	return !n.isHidden
}
func (n *nodeEmbed) SetVisible(v bool) {
	n.isHidden = !v
}

func (n *nodeEmbed) IsEnabled() bool {
	return !n.isDisabled
}
func (n *nodeEmbed) SetEnabled(e bool) {
	n.isDisabled = !e
}

func (n *nodeEmbed) Update(t time.Time) {}

func (n *nodeEmbed) Draw(gc *gg.Context) {
	n.wrapper.Draw(gc)
}

//-----------------------------------------------------------------------------

type Window interface {
	Bounds() image.Rectangle
	Image() *image.RGBA
	SetEventSource(eventSrc *EventSource)
	Run()
	Stop()
	Init()
	Update(t time.Time)
	Refresh()
}

//-----------------------------------------------------------------------------

type windowEmbed struct {
	gc         *gg.Context
	bounds     geom.Rectangle[int]
	isRunning  bool
	eventSrc   *EventSource
	Root       Container
	ActiveNode Node
}

func (a *windowEmbed) Bounds() image.Rectangle {
	return a.bounds.ToInt()
}

func (a *windowEmbed) Image() *image.RGBA {
	return a.gc.Image().(*image.RGBA)
}

func (w *windowEmbed) SetEventSource(eventSrc *EventSource) {
	w.eventSrc = eventSrc
}

func (w *windowEmbed) Run() {
	var node Node

	w.isRunning = true
	for ev := range w.eventSrc.EventQ {
		if !w.isRunning {
			break
		}
		if w.Root == nil {
			continue
		}
		// Kann auf jeden fall aufgerufen werden - in bestimmten
		// Situationen fangen wir aber damit nichts an.
		node, ev.Pos = w.Root.FindTarget(ev.Pos)
		switch ev.Type {
		case MoveEvent:
			if w.ActiveNode != node {
				if w.ActiveNode != nil {
					evNew := ev
					evNew.Type = LeaveEvent
					w.ActiveNode.OnInputEvent(evNew)
				}
				if node != nil {
					evNew := ev
					evNew.Type = EnterEvent
					node.OnInputEvent(evNew)
				}
				w.ActiveNode = node
			}
			if w.ActiveNode != nil {
				w.ActiveNode.OnInputEvent(ev)
			}
		case DragEvent, ReleaseEvent:
			if w.ActiveNode != nil {
				w.ActiveNode.OnInputEvent(ev)
			}
		case QuitEvent:
			break
		default:
			if node != nil {
				node.OnInputEvent(ev)
			}
		}
	}
	log.Printf("Run() of a window is terminating")
}

func (w *windowEmbed) Stop() {
	w.isRunning = false
}

func (w *windowEmbed) Init() {}

func (w *windowEmbed) Update(t time.Time) {}

func (w *windowEmbed) Refresh() {
	w.gc.Clear(colors.Black)
	w.Root.Draw(w.gc)
}

//-----------------------------------------------------------------------------

var (
	GlobDebug       bool          = false
	GlobRefreshRate time.Duration = 30 * time.Millisecond
)

type Application struct {
	disp    *GC9503CV
	win     Window
	Timer   *Stopwatch
	mainImg *image.RGBA
	//pixBuf    *iliimg.ILIImage
	mouse     *Mouse
	eventSrc  *EventSource
	isRunning bool
	//frame     image.Image
	wg sync.WaitGroup
}

func NewApplication(disp *GC9503CV) *Application {
	a := &Application{}
	a.disp = disp
	a.Timer = NewStopwatch("Rendering Pipeline")
	a.Timer.SetLapNames(
		"Update  (win)",
		"Refresh (win)",
		"Compose (app)",
		"Convert (app)",
		"Send    (app)",
	)
	a.mainImg = image.NewRGBA(disp.DrawRect().ToInt())
	//a.pixBuf = iliimg.NewILIImage(disp.DispBounds().ToInt())
	//a.pixBuf.SetLSBFirst()

	a.mouse = NewMouse(LeftPtrCursor)

	a.eventSrc = OpenEventSource()
	a.eventSrc.Mouse = a.mouse
	a.eventSrc.SetPosRange(disp.DrawRect())

	//log.Printf("disp.DrawRect(): %v", disp.DrawRect())
	//log.Printf("a.mouse.Pos     : %v", a.mouse.Pos)
	//log.Printf("a.mouse.Bounds(): %v", a.mouse.Bounds())

	return a
}

func (a *Application) SetWindow(win Window) {
	a.win = win
	a.win.SetEventSource(a.eventSrc)
}

func (a *Application) Window() Window {
	return a.win
}

//func (a *Application) SetFrame(img image.Image) {
//	if img.Bounds().Size() != a.mainImg.Rect.Size() {
//		log.Fatalf("Frame must have the same size as the display (%v vs. %v)",
//			img.Bounds().Size(), a.mainImg.Rect)
//	}
//	a.frame = img
//}

func (a *Application) Run() {
	//log.Printf("app.Run(): ...")
	a.isRunning = true
	//log.Printf("  > a.wg.Go(a.drawThread))")
	a.wg.Go(a.drawThread)
	if a.win != nil {
		//log.Printf("  > a.wg.Go(a.win.Run)")
		a.wg.Go(a.win.Run)
	}
	//log.Printf("  > a.eventSrc.Start()")
	a.eventSrc.Start()
	//log.Printf("  > a.wg.Wait()")
	a.wg.Wait()
	//log.Printf("app.Run(): done!")
}

func (a *Application) Stop() {
	//log.Printf("app.Stop(): ...")
	a.isRunning = false
	//log.Printf("  > a.win.Stop()")
	a.win.Stop()
	//log.Printf("  > a.eventSrc.Stop()")
	a.eventSrc.Stop()
	//log.Printf("app.Stop(): done")
}

func (a *Application) drawThread() {
	ticker := time.NewTicker(GlobRefreshRate)
	defer ticker.Stop()
	a.win.Init()
	for t := range ticker.C {
		if !a.isRunning {
			break
		}
		a.Timer.Start()
		a.win.Update(t)
		a.Timer.Lap()

		a.win.Refresh()
		a.Timer.Lap()

		draw.Draw(a.mainImg, a.win.Bounds().Add(a.mainImg.Rect.Min),
			a.win.Image(), image.Point{}, draw.Src)
		draw.Draw(a.mainImg, a.mouse.Bounds().Add(a.mainImg.Rect.Min),
			a.mouse.Image(), image.Point{}, draw.Over)
		//		if a.frame != nil {
		//			draw.Draw(a.mainImg, a.frame.Bounds().Add(a.mainImg.Rect.Min),
		//				a.frame, image.Point{}, draw.Over)
		//		}
		a.Timer.Lap()

		//a.pixBuf.Convert(a.mainImg, a.disp.rot)
		//a.Timer.Lap()

		a.disp.Send(a.mainImg)
		a.Timer.Stop()
	}
	//log.Printf("drawThread is terminating")
}

//-----------------------------------------------------------------------------

// Konvertiert eine Fliesskommazahl in eine Festkommazahl mit 6 Bits fuer
// die Nachkommastellen.
func flt2fix(x float64) fixed.Int26_6 {
	return fixed.Int26_6(math.Round(x * 64))
}

// Konvertiert eine Festkommazahl in das Fliesskommaformat.
func fix2flt(x fixed.Int26_6) float64 {
	const shift, mask = 6, 1<<6 - 1
	if x >= 0 {
		return float64(x>>shift) + float64(x&mask)/64
	}
	x = -x
	if x >= 0 {
		return -(float64(x>>shift) + float64(x&mask)/64)
	}
	return 0
}
