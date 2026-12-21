//go:build ignore

package main

import (
	"flag"
	"fmt"
	"image"
	"image/draw"
	_ "image/png"
	"log"
	"os"

	draw2 "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"

	"github.com/stefan-muehlebach/gc9503cv/framebuffer"
	"github.com/stefan-muehlebach/gc9503cv/geom"
	"github.com/stefan-muehlebach/gc9503cv/iliimg"
)

func main() {
	var count int
	var method int
	var rotate geom.RotationType
	var s2d f64.Aff3
	var imgRect image.Rectangle

	flag.IntVar(&count, "count", 1, "number of iterations")
	flag.IntVar(&method, "method", 0, "technology for copying: "+
		"0: Transform(); 1: copy()")
	flag.Var(&rotate, "rotate", "Rotation")
	flag.Parse()

	if len(flag.Args()) != 1 {
		log.Fatalf("usage: %s <png-file>", os.Args[0])
	}

	fb, err := framebuffer.Open("/dev/fb0")
	if err != nil {
		log.Fatal(err)
	}
	defer fb.Close()
	log.Printf("Framebuffer bounds: %v", fb.Bounds())

	fh, err := os.Open(flag.Args()[0])
	if err != nil {
		log.Fatal(err)
	}
	defer fh.Close()

	canvas, _, err := image.Decode(fh)
	if err != nil {
		log.Fatal(err)
	}

	switch rotate {
	case geom.Rot000:
		s2d = [6]float64{1, 0, 0, 0, 1, 0}
		imgRect = image.Rectangle{Max: image.Point{360, 960}}
	case geom.Rot090:
		s2d = [6]float64{0, 1, 0, -1, 0, 960}
		imgRect = image.Rectangle{Max: image.Point{960, 360}}
	case geom.Rot180:
		s2d = [6]float64{-1, 0, 480, 0, -1, 960}
		imgRect = image.Rectangle{Max: image.Point{360, 960}}
	case geom.Rot270:
		s2d = [6]float64{0, -1, 480, 1, 0, 0}
		imgRect = image.Rectangle{Max: image.Point{960, 360}}
	}

	img := image.NewRGBA(imgRect)
	ili := iliimg.NewILIImage(image.Rectangle{Max: image.Point{360, 960}})
	ili.SetLSBFirst()

	watch := NewStopwatch("Framebuffer")
	watch.SetLapNames("Convert", "Send   ")

	draw.Draw(img, canvas.Bounds(), canvas, image.Point{}, draw.Over)
	for range count {
		switch method {
		case 0:
			watch.Start()
			draw2.NearestNeighbor.Transform(fb, s2d, img, img.Bounds(),
				draw2.Src, nil)
			watch.Stop()
		case 1:
			watch.Start()
			ili.Convert(img, rotate)
			watch.Lap()
			for col := range 960 {
				srcA, srcB := 2*(col*360), 2*(col*360+360)
				dstA, dstB := 2*(col*480+60), 2*(col*480+420)
				copy(fb.Pix[dstA:dstB], ili.Pix[srcA:srcB])
			}
			watch.Stop()
		default:
			log.Fatalf("no method with index %d found", method)
		}
	}

	fmt.Printf("watch: %v  (%v .. %v)\n", watch.Avg(0), watch.Min(0), watch.Max(0))
	if watch.NumLaps > 1 {
		for i := range watch.NumLaps {
			j := i + 1
			fmt.Printf("%s: %v  (%v .. %v)\n", watch.LapName(j), watch.Avg(j), watch.Min(j), watch.Max(j))
		}
	}
	fb.Close()
}
