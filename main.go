package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"periph.io/x/host/v3"

	"github.com/stefan-muehlebach/gc9503cv/geom"
)

//----------------------------------------------------------------------------

const (
	debugFlag = false
)

//----------------------------------------------------------------------------

var (
	windowList = []string{
		"Fading color stripes in RGB",
		"Moving polygons",
		"Moving circles",
		"3D Animation of Polyhedrons",
		"Geometric patterns using GoColors",
		"Showing all available fonts",
		"Shuffle parts of an image randomly",
		"AdaGUI",
		"Simple Painter",
		"Sprites Demo",
		"Slideshow",
		"PLASMA!",
	}
)

//----------------------------------------------------------------------------

func main() {
	var disp *GC9503CV
	var app *Application
	var dispRect, drawRect geom.Rectangle[int]
	var progIdx int
	var timeout time.Duration
	var rotate geom.RotationType
	var numObjs int
	var doInit bool
	var direct bool
	var doLoop bool
	//	var frameFile string
	var win Window
	var winInfo string
	var sigChan chan os.Signal

	for i, txt := range windowList {
		winInfo += fmt.Sprintf("\n%d - %s", i, txt)
	}

	flag.BoolVar(&doLoop, "loop", false, "Play animations in a loop")
	flag.BoolVar(&GlobDebug, "debug", false, "Turn debug messages on")
	flag.BoolVar(&direct, "direct", false, "Write direct to Framebuffer")
	flag.BoolVar(&doInit, "init", false, "Send init sequence to Screen")
	flag.IntVar(&numObjs, "objs", 0, "Number of objects")
	//	flag.StringVar(&frameFile, "frame", "", "Take static frame from this file")
	flag.IntVar(&progIdx, "prog", -1, "Index of program to play"+winInfo)
	flag.Var(&rotate, "rotate", "Rotation of the screen")
	flag.DurationVar(&timeout, "timeout", 10*time.Second,
		"Duration of program.")
	flag.Parse()

	StartProfiling()
	defer StopProfiling()

	if _, err := host.Init(); err != nil {
		log.Fatalf("host.Init(): %v", err)
	}

	disp = Open(rotate)
	if doInit {
		disp.Init(true)
	}
	if progIdx < 0 {
		disp.Close()
		return
	}
	dispRect = disp.DispRect()
	drawRect = disp.DrawRect()

	if GlobDebug {
		log.Printf("display rect: %v", dispRect)
		log.Printf("drawing rect: %v", drawRect)
	}

	// log.Printf("PropsMap: %v\n", props.PropsMap)

	sigChan = make(chan os.Signal)
	signal.Notify(sigChan, os.Interrupt)
	go func() {
		<-sigChan
		app.Stop()
		doLoop = false
	}()

	app = NewApplication(disp)

	//	if frameFile != "" {
	//		frameImg, err := gg.LoadPNG(frameFile)
	//		if err != nil {
	//			log.Fatalf("Couldn't load frame: %v", err)
	//		}
	//		app.SetFrame(frameImg)
	//	}

	for {
		switch progIdx {
		case 0:
			win = NewStripeWindow(drawRect, colorList)
		case 1:
			win = NewPolygonWindow(drawRect)
		case 2:
			win = NewCircleWindow(drawRect)
		case 3:
			win = NewPolyhedronWindow(drawRect)
		case 4:
			win = NewGoColorWindow(drawRect)
		case 5:
			win = NewFontsWindow(drawRect)
		case 6:
			win = NewShuffleWindow(drawRect)
		case 7:
			win = NewAdaGUIWindow(drawRect)
		case 8:
			win = NewPainterWindow(drawRect)
		case 9:
			win = NewSpriteWindow(drawRect)
		case 10:
			win = NewImageWindow(drawRect)
		case 11:
			win = NewShaderWindow(drawRect)
		default:
			log.Fatalf("No program with index %d found!", progIdx)
		}

		log.Printf("Playing program no %d: '%s'", progIdx, windowList[progIdx])
		time.AfterFunc(timeout, app.Stop)
		app.SetWindow(win)
		app.Run()

		log.Printf("----------------------------------------------------")
		log.Printf("Timing statistics:")
		for i := range app.Timer.NumLaps {
			name := app.Timer.LapName(i + 1)
			aver := app.Timer.Avg(i + 1)
			mini := app.Timer.Min(i + 1)
			maxi := app.Timer.Max(i + 1)
			log.Printf("- %-13s: %v  (%v .. %v)", name, aver, mini, maxi)
		}
		name := app.Timer.LapName(0)
		aver := app.Timer.Avg(0)
		mini := app.Timer.Min(0)
		maxi := app.Timer.Max(0)
		log.Printf("")
		log.Printf("  %-13s: %v  (%v .. %v)", name, aver, mini, maxi)
		log.Printf("----------------------------------------------------")

		if !doLoop {
			break
		}
		progIdx = (progIdx + 1) % len(windowList)
	}
}
