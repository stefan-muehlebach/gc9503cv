package main

import (
	"errors"
	"log"
	"os"
	"time"

	evdev "github.com/holoplot/go-evdev"
	"github.com/stefan-muehlebach/gc9503cv/geom"
)

// Mit diesem Datentyp werden die unterschiedlichen Event-Arten abgebildet,
// welche durch das Druecken auf den Bildschirm an die GUI-Elemente gesendet
// werden koennen. Es ist Aufgabe der Objekte 'Screen' und 'Window', aus den
// rohen Ereginisse vom Touchscreen (Press, Drag, Release) diese Events zu
// erzeugen.
type EventType uint32

const (
	// Die folgenden Event-Typen werden durch ein Zeigegeraet (Maus, Finger)
	// erzeugt:

	// Mit Einfuehrung der Maus, wird dieses Event (fahren ohne eine Taste
	// gedrueckt zu halten) relevant.
	MoveEvent EventType = iota
	// Im Unterschied zur Maus, kann ein 'Wandern' des Druckpunktes (Finger
	// oder Maus) nur erkannt werden, wenn man den Bildschirm beruehrt.
	// D.h. es gibt nur Drag-Events - ein Move-Event ist unbekannt.
	DragEvent
	// PressEvent wird erzeugt, wenn der Finger oder Stift auf ein Objekt
	// gedrueckt wird. Dieses Event ist vergleichbar mit einem Press-Event
	// durch die Maus.
	PressEvent
	// ReleaseEvent wird erzeugt, wenn man den Finger oder Stift wieder vom
	// Bildschirm hebt - vergleichbar mit dem Loslassen der Maustaste.
	ReleaseEvent
	// Wird laengere Zeit auf ein bestimmtes Objekt gedrueckt, erzeugt dies
	// das LongPressEvent-Event (siehe auch die Konstanten LongPressThreshold
	// und NearThreshold).
	LongPressEvent
	// Ein ClickEvent, bzw. DoubleClickEvent entspricht dem Klicken resp.
	// Doppelklicken mit der Maus. Es gibt sowohl zeitliche, als auch
	// raeumliche Grenzen, wann ein Click, resp. DoubleClick erzeugt wird
	// (siehe Konstanten weiter unten).
	ClickEvent
	DoubleClickEvent

	// Wurde das Mausrad gedreht
	WheelEvent

	// Die naechsten 3 Events sind spezifisch fuer eine Tastatur
	//
	KeyPressEvent
	KeyReleaseEvent
	KeyTypeEvent

	// Dies sind bereits appl. Events, welche intern von der Appl. erzeugt
	// werden.
	// Verlaesst oder Betritt der Druckpunkt beim Wandern ein Objekt, dann
	// werden die Events LeaveEvent, resp. EnterEvent gesendet.
	EnterEvent
	LeaveEvent

	// Diesen Event-Typ verwendet die Applikation, um beim Stoppen mit diesem
	// Event allfaellige Handler korrekt zu terminieren.
	QuitEvent
	numEvents
)

// Damit beim Debuggen klar ist, um welchen Event-Typ es sich handelt,
// implementiert Type das Stringer-Interface.
func (t EventType) String() string {
	switch t {
	case MoveEvent:
		return "Move"
	case DragEvent:
		return "Drag"
	case PressEvent:
		return "Press"
	case ReleaseEvent:
		return "Release"
	case LongPressEvent:
		return "LongPress"
	case ClickEvent:
		return "Click"
	case DoubleClickEvent:
		return "DoubleClick"
	case WheelEvent:
		return "Wheel"
	case EnterEvent:
		return "Enter"
	case LeaveEvent:
		return "Leave"
	case QuitEvent:
		return "Quit"
	default:
		return "(Unknown Type)"
	}
}

type MouseButton byte

const (
	LeftButton MouseButton = (1 << iota)
	MiddleButton
	RightButton
)

func (b *MouseButton) Set(btn MouseButton) {
	*b |= btn
}

func (b *MouseButton) Clear(btn MouseButton) {
	*b &^= btn
}

func (b MouseButton) IsSet(val MouseButton) bool {
	return b&val != 0x00
}

// Mit Modifiers sind bestimmte Tasten auf der Tastatur gemeint, die ein
// Event beeinflussen, resp. "modifizieren" koennen. Aktuell sind dies
// die Shift-, die Ctrl- und die Alt-Tasten (wobei nicht zwischen der linken
// und der rechten Seite der Tastatur unterschieden wird).
type Modifiers uint32

const (
	ModShift Modifiers = (1 << iota)
	ModCtrl
	ModAlt
)

func (m *Modifiers) Set(val Modifiers) {
	*m |= val
}

func (m *Modifiers) Clear(val Modifiers) {
	*m &^= val
}

func (m Modifiers) IsSet(val Modifiers) bool {
	return m&val != 0x00
}

//----------------------------------------------------------------------------

const (
	// ClickDuration ist die Zeit, welche max. zwischen Press und Release
	// vergehen darf, damit dieses Ereignis als Tap interpretiert wird.
	ClickDuration = 200 * time.Millisecond
	// Analog dazu ist DoubleClickDuration die max. Dauer welche zwischen zwei
	// Click-Ereignissen vergehen darf, damit sie zusammen als DoubleClick
	// interpretiert werden.
	DoubleClickDuration = 200 * time.Millisecond
	// Drueckt der Benutzer fuer mehr als LongPressThreshold auf ein Objekt,
	// wird ein LongPress-Event erzeugt.
	LongPressThreshold = 400 * time.Millisecond
	// Fuer die Ereignisse Click, DoubleClick und auch LongPress darf sich der
	// Finger auf dem TouchScreen nicht zu stark bewegen. Der maximale Abstand
	// zwischen dem Press-Event und der aktuellen Position darf nicht mehr
	// NearThreshold betragen.
	NearThreshold = 8.0
)

const (
	eventQueueSize = 30
)

// Dies ist der Funktionstyp für den PenEvent-Handler - also jene Funktion,
// welche beim Eintreffen eines Interrupts vom STMPE610 aufgerufen werden
// soll.
type InputEventChan chan InputEvent

// Dieser Typ steht fuer das SPI Interface zum STMPE - dem Touchscreen.
type EventSource struct {
	devs   []*evdev.InputDevice
	EventQ InputEventChan
	//LeftBtn, MiddleBtn, RightBtn int32
	Mouse *Mouse
	//Pos               geom.Point[int]
	posRange          geom.Rectangle[int]
	Wheel             int
	isOpen, isRunning bool
}

var (
	devFiles = []string{
		"/dev/input/myMouse",
		"/dev/input/myKeyboard",
	}
)

// Funktionen
func OpenEventSource() *EventSource {
	s := &EventSource{}
	for _, devFile := range devFiles {
		dev, err := evdev.Open(devFile)
		if err != nil {
			log.Fatalf("evdev.Open failed: %v", err)
		}
		s.devs = append(s.devs, dev)
	}
	//s.LeftBtn, s.MiddleBtn, s.RightBtn = 0, 0, 0
	s.EventQ = make(chan InputEvent, eventQueueSize)
	s.isOpen = true
	return s
}

func (s *EventSource) Close() {
	if !s.isOpen {
		return
	}
	close(s.EventQ)
	s.isOpen = false
}

func (s *EventSource) SetPosRange(rect geom.Rectangle[int]) {
	s.posRange = rect
	s.Mouse.Pos = rect.Center()
}

func (s *EventSource) Start() {
	log.Printf("EventSource.Start()")
	if s.isRunning {
		log.Printf("  ... does already run")
		return
	}
	for _, dev := range s.devs {
		go s.processEvents(dev)
	}
	s.isRunning = true
}

func (s *EventSource) Stop() {
	log.Printf("EventSource.Stop()")
	if !s.isRunning {
		log.Printf("  ... does not run")
		return
	}
	//log.Printf("EventSource.Stop(): > 1 <")
	s.isRunning = false
	for _, dev := range s.devs {
		dev.Close()
	}
	//log.Printf("EventSource.Stop(): > 2 <")
	s.enqueueEvent(InputEvent{Type: QuitEvent})
	//log.Printf("EventSource.Stop(): > 3 <")
}

// Diese Funktion wird von 'aussen' aufgerufen und gibt das nächste Pen-Event
// zurück. Es ist eine Alternative zum Lesen aus der öffentlichen Event-Queue.
func (s *EventSource) WaitForEvent() InputEvent {
	return <-s.EventQ
}

//-----------------------------------------------------------------------------

// Mit dieser Funktion wird ein neues Event in die zentrale Event-Queue
// gestellt (welche dann von der Applikation ausgelesen werden muss).
// Diese Operation darf nicht blockierend ausgeführt werden, andernfalls
// würde der Event-Handler blockiert - was in meinen Augen gravierender ist.
//
// Mit dem auskommentierten Code kann für Testzwecke dafür gesorgt werden,
// dass bei einem Fehler ein Runtime-Panic ausgelöst wird.
func (s *EventSource) enqueueEvent(ev InputEvent) {
	defer func() {
		if x := recover(); x != nil {
			log.Printf("Runtime panic: %v\n", x)
		}
	}()
	select {
	case s.EventQ <- ev:
	default:
		log.Printf("Sending not possible: event queue full!\n")
	}
}

var (
	ev InputEvent
)

func (s *EventSource) processEvents(dev *evdev.InputDevice) {
	for {
		e, err := dev.ReadOne()
		if err != nil {
			if errors.Is(err, os.ErrClosed) {
				return
			}
			log.Fatalf("ReadOne() failed: %v", err)
		}
		switch e.Type {
		case evdev.EV_REL:
			ev.Time = time.Now()
			switch e.Code {
			case evdev.REL_X, evdev.REL_Y:
				if e.Code == evdev.REL_X {
					s.Mouse.Pos.X += int(e.Value)
					if s.Mouse.Pos.X < s.posRange.Min.X {
						s.Mouse.Pos.X = s.posRange.Min.X
					} else if s.Mouse.Pos.X >= s.posRange.Max.X {
						s.Mouse.Pos.X = s.posRange.Max.X - 1
					}
				} else {
					s.Mouse.Pos.Y += int(e.Value)
					if s.Mouse.Pos.Y < s.posRange.Min.Y {
						s.Mouse.Pos.Y = s.posRange.Min.Y
					} else if s.Mouse.Pos.Y >= s.posRange.Max.Y {
						s.Mouse.Pos.Y = s.posRange.Max.Y - 1
					}
				}
				if ev.Button > 0 {
					ev.Type = DragEvent
				} else {
					ev.Type = MoveEvent
				}
				ev.Pos = s.Mouse.Pos.ToFloat()
				s.enqueueEvent(ev)
			case evdev.REL_WHEEL:
				s.Wheel += int(e.Value)
				ev.Type = WheelEvent
				ev.Wheel = int(e.Value)
				s.enqueueEvent(ev)
				ev.Wheel = 0
			default:
				continue
			}

		case evdev.EV_KEY:
			ev.Time = time.Now()
			ev.Pos = s.Mouse.Pos.ToFloat()
			switch e.Code {
			case evdev.BTN_LEFT, evdev.BTN_RIGHT, evdev.BTN_MIDDLE:
				switch e.Code {
				case evdev.BTN_LEFT:
					ev.Button = LeftButton
				case evdev.BTN_RIGHT:
					ev.Button = RightButton
				case evdev.BTN_MIDDLE:
					ev.Button = MiddleButton
				}

				switch e.Value {
				case 1:
					ev.Type = PressEvent
					ev.InitTime = ev.Time
					ev.InitPos = ev.Pos
					ev.LongPressed = false

					go func() {
						evCopy := ev
						time.Sleep(LongPressThreshold)
						if (ev.Type == PressEvent || ev.Type == DragEvent) &&
							ev.Button == evCopy.Button &&
							ev.InitPos.Distance(ev.Pos) < NearThreshold {
							ev.LongPressed = true
							evCopy = ev
							evCopy.Type = LongPressEvent
							evCopy.Time = time.Now()
							s.enqueueEvent(evCopy)
						}
					}()
					s.enqueueEvent(ev)

				case 0:
					ev.Type = ReleaseEvent
					s.enqueueEvent(ev)

					if ev.InitPos.Distance(ev.Pos) < NearThreshold &&
						ev.Time.Sub(ev.InitTime) < ClickDuration {
						ev.Type = ClickEvent
						s.enqueueEvent(ev)
					}
					ev.InitPos = Point{}
					ev.InitTime = time.Time{}
					ev.LongPressed = false
					ev.Button = 0x00

				case 2:
					// Fuer repetition eines buttons.
				}
			case evdev.KEY_LEFTSHIFT, evdev.KEY_RIGHTSHIFT:
				switch e.Value {
				case 0:
					ev.Modifiers = ev.Modifiers &^ ModShift
				case 1:
					ev.Modifiers = ev.Modifiers | ModShift
				}
				//log.Printf("%+v", ev)
			case evdev.KEY_LEFTCTRL, evdev.KEY_RIGHTCTRL:
				switch e.Value {
				case 0:
					ev.Modifiers = ev.Modifiers &^ ModCtrl
				case 1:
					ev.Modifiers = ev.Modifiers | ModCtrl
				}
			case evdev.KEY_LEFTALT, evdev.KEY_RIGHTALT:
				switch e.Value {
				case 0:
					ev.Modifiers = ev.Modifiers &^ ModAlt
				case 1:
					ev.Modifiers = ev.Modifiers | ModAlt
				}
			}
		default:
			continue
		}
	}
}

//----------------------------------------------------------------------------

// Jedes Ereignis des Touchscreens wird durch eine Variable des Typs
// 'Event' repraesentiert.
type InputEvent struct {
	Type           EventType
	InitTime, Time time.Time
	InitPos, Pos   Point // geom.Point[int]
	Button         MouseButton
	Wheel          int
	LongPressed    bool
	Modifiers      Modifiers
}
