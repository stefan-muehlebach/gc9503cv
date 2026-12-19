package main

import (
	"log"
	"math"
	"math/rand/v2"
	"sort"
	"time"

	"github.com/stefan-muehlebach/gc9503cv/geom"
	"github.com/stefan-muehlebach/gg"
	"github.com/stefan-muehlebach/gg/colors"
)

const (
	defNumCircles = 30
	doTesting     = false
)

func RandVel(low, high float64) float64 {
	v := 2.0*rand.Float64() - 1.0
	if v >= 0.0 {
		return low + v*(high-low)
	} else {
		return -low + v*(high-low)
	}
}

type CircleWin struct {
	windowEmbed
	selection Node
	canvas    *Group
}

func NewCircleWindow(bounds geom.Rectangle[int]) *CircleWin {
	a := &CircleWin{}
	a.bounds = bounds
	a.gc = gg.NewContext(a.bounds.Dx(), a.bounds.Dy())

	root := NewGroup()
	root.Layout = NewPadLayout(5)
	root.SetSize(bounds.ToFloat().Size())

	a.canvas = NewGroup()
	a.canvas.Layout = &NullLayout{}
	root.Add(a.canvas)

	//log.Printf("a.canvas.Bounds(): %v", a.canvas.Bounds())
	//log.Printf("a.canvas.Rect()  : %v", a.canvas.Rect())

	if !doTesting {
		// A bunch of hungry random floating circles
		for range defNumCircles {
			a.canvas.Add(NewCircle(a.canvas.Rect(), colors.Purples))
		}
	} else {

		// Test zone to study the effects of individual circles and
		// their behaviour.
		size1 := Point{50, 50}
		size2 := Point{100, 100}
		pos1 := Point{180, 180}
		pos2 := Point{180, 960 - 180}

		c1 := NewCircle(a.canvas.Rect(), colors.Blues)
		c1.SetSize(size1)
		c1.SetPos(pos1.Sub(size1.Mul(0.5)))
		c1.vel = Point{0, 6}

		c2 := NewCircle(a.canvas.Rect(), colors.Greens)
		c2.SetSize(size2)
		c2.SetPos(pos2.Sub(size2.Mul(0.5)))
		c2.vel = Point{0, -2}

		a.canvas.Add(c1, c2)
	}

	// Set event handler for almost all known events.
	root.SetOnClick(func(ev InputEvent) {
		log.Printf("Click in the root object")
	})

	a.canvas.SetOnClick(func(ev InputEvent) {
		switch {
		case ev.Button.IsSet(LeftButton):
			c := NewCircle(a.canvas.Rect(), colors.Greens)
			pt := ev.Pos.Sub(a.canvas.Pos())
			c.SetPos(pt.SubXY(c.r, c.r))
			a.canvas.Add(c)
		}
	})
	a.Root = root

	return a
}

func (a *CircleWin) Init() {
	a.gc.SetLineWidth(2.0)
	a.gc.SetLineCapRound()
	a.gc.SetLineJoinRound()
}

func (a *CircleWin) Update(t time.Time) {
	a.Root.Update(t)

	for el := a.canvas.childList.Front(); el != nil; el = el.Next() {
		this := el.Value.(*Circle)
		for oel := a.canvas.childList.Front(); oel != nil; oel = oel.Next() {
			other := oel.Value.(*Circle)
			if this.r <= other.r {
				continue
			}
			if this.Overlaps(other) {
				//t := other.r / (this.r + other.r)
				//this.fillColor = this.fillColor.Interpolate(other.fillColor, t)
				//this.r += math.Cbrt(other.r)
				//this.SetSize(Point{2 * this.r, 2 * this.r})
				if len(other.victims) > 0 {
					this.victims = append(this.victims, other.victims...)
				}
				this.victims = append(this.victims, Victim{other.r, other.fillColor})
				sort.Slice(this.victims, func(i, j int) bool {
					return this.victims[i].r > this.victims[j].r
				})
				A1 := this.r * this.r * math.Pi
				A2 := other.r * other.r * math.Pi
				this.vel = this.vel.Mul(A1 / (A1 + A2)).Add(other.vel.Mul(A2 / (A1 + A2)))
				a.canvas.childList.Remove(oel)
			}
		}
	}
}

func (a *CircleWin) Refresh() {
	a.gc.Clear(colors.DarkSlateGrey)
	a.Root.Draw(a.gc)
}

//-----------------------------------------------------------------------

const (
	radMin = 15.0
	radMax = 60.0
	velMin = 0.7
	velMax = 3.5
)

type Victim struct {
	r         float64
	fillColor colors.RGBA
}

type Circle struct {
	nodeEmbed
	rect                             Rectangle
	vel                              Point
	r                                float64
	fillColor                        colors.RGBA
	isActive, isSelected, isDragging bool
	victims                          []Victim
}

func NewCircle(rect Rectangle, colGrp colors.ColorGroup) *Circle {
	var dp Point

	c := &Circle{}
	c.Init(c)
	c.InitProp("Circle")
	c.rect = rect
	t := rand.Float64()
	c.r = (1.0-t)*radMin + t*radMax
	c.size = Point{2 * c.r, 2 * c.r}
	r := rect.Inset(c.r, c.r)
	mp := r.RelPos(rand.Float64(), rand.Float64())
	c.pos = mp.SubXY(c.r, c.r)
	vel := (1.0-t)*velMax + t*velMin
	dir := 2.0 * math.Pi * rand.Float64()
	c.vel = Point{vel * math.Sin(dir), vel * math.Cos(dir)}
	c.fillColor = colors.RandColorByGroup(colGrp).Alpha(0.8)
	c.victims = make([]Victim, 0)

	c.SetOnPress(func(ev InputEvent) {
		if ev.Button.IsSet(LeftButton) {
			c.isDragging = true
			dp = ev.Pos.Sub(c.Pos())
		}
	})

	c.SetOnDrag(func(ev InputEvent) {
		if c.isDragging {
			c.SetPos(ev.Pos.Sub(dp))
		}
	})

	c.SetOnRelease(func(ev InputEvent) {
		if ev.Button.IsSet(LeftButton) {
			c.isDragging = false
		}
	})

	c.SetOnEnter(func(ev InputEvent) {
		c.isActive = true
	})
	c.SetOnLeave(func(ev InputEvent) {
		c.isActive = false
	})

	c.SetOnClick(func(ev InputEvent) {
		if ev.Button.IsSet(LeftButton) {
			c.isSelected = !c.isSelected
		}
		if ev.Button.IsSet(RightButton) {
			c.parent.Del(c)
		}
	})

	return c
}

func (c *Circle) Update(t time.Time) {
	if c.isDragging {
		return
	}
	c.pos.Move(c.vel)
	b := c.Bounds()
	if b.Min.X < c.rect.Min.X || b.Max.X > c.rect.Max.X {
		c.vel.X *= -1.0
		c.pos.X += c.vel.X
	}
	if b.Min.Y < c.rect.Min.Y || b.Max.Y > c.rect.Max.Y {
		c.vel.Y *= -1.0
		c.pos.Y += c.vel.Y
	}
}

func (c *Circle) SetSize(size Point) {
	sz := min(size.X, size.Y)
	c.r = sz / 2.0
	ds := c.size.X - sz
	c.pos = c.pos.AddXY(ds/2.0, ds/2.0)
	c.size = Point{2 * c.r, 2 * c.r}
}

func (c *Circle) Bounds() Rectangle {
	return Rectangle{Min: c.pos, Max: c.pos.Add(c.size)}
}

func (c *Circle) FindTarget(pt Point) (Node, Point) {
	mp := c.pos.AddXY(c.r, c.r)
	if mp.Distance(pt) <= c.r {
		return c, pt
	} else {
		return nil, Point{}
	}
}

func (c *Circle) Draw(gc *gg.Context) {
	mp := c.pos.AddXY(c.r, c.r)
	gc.DrawCircle(mp.X, mp.Y, c.r)

	if c.isActive {
		gc.SetLineWidth(c.PushedBorderWidth())
	} else {
		gc.SetLineWidth(c.BorderWidth())
	}
	gc.SetLineColor(c.BorderColor())
	gc.SetFillColor(c.fillColor)
	gc.FillStroke()

	gc.SetLineWidth(c.BorderWidth())
	for _, victim := range c.victims {
		gc.SetFillColor(victim.fillColor)
		gc.DrawCircle(mp.X, mp.Y, victim.r)
		gc.FillStroke()
	}

	if c.isSelected {
		b := c.Bounds()
		l := c.r / 3.0
		//mp := c.pos.AddXY(c.r, c.r)

		gc.SetLineWidth(3.0)
		gc.SetLineColor(colors.Red)
		gc.MoveTo(b.Min.X, b.Min.Y+l)
		gc.LineTo(b.Min.X, b.Min.Y)
		gc.LineTo(b.Min.X+l, b.Min.Y)

		gc.MoveTo(b.Max.X-l, b.Min.Y)
		gc.LineTo(b.Max.X, b.Min.Y)
		gc.LineTo(b.Max.X, b.Min.Y+l)

		gc.MoveTo(b.Max.X, b.Max.Y-l)
		gc.LineTo(b.Max.X, b.Max.Y)
		gc.LineTo(b.Max.X-l, b.Max.Y)

		gc.MoveTo(b.Min.X+l, b.Max.Y)
		gc.LineTo(b.Min.X, b.Max.Y)
		gc.LineTo(b.Min.X, b.Max.Y-l)

		//gc.DrawLine(mp.X-l, mp.Y, mp.X+l, mp.Y)
		//gc.DrawLine(mp.X, mp.Y-l, mp.X, mp.Y+l)

		gc.Stroke()
	}
}

func (c *Circle) Overlaps(c2 *Circle) bool {
	mp1 := c.pos.AddXY(c.r, c.r)
	mp2 := c2.pos.AddXY(c2.r, c2.r)
	d := mp1.Distance(mp2)
	return c.r >= d+c2.r
}
