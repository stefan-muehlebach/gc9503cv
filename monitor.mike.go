//go:build ignore

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sync"

	evdev "github.com/mikegio27/go-evdev"

	"github.com/stefan-muehlebach/gc9503cv/event"
	"github.com/stefan-muehlebach/gc9503cv/event/key"
	"github.com/stefan-muehlebach/gc9503cv/event/mouse"
)

var (
	devices  [2]*evdev.Device
	handlers [2]InputHandler

	modifiers key.Modifiers
)

func main() {
	var err error

	grab := flag.Bool("grab", false, "grab each device exclusively (EVIOCGRAB)")
	flag.Parse()

	queue := make(event.EventQueue, 64)

	devices[0], devices[1], err = openDevices()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	handlers[0] = enqueueMouseEvents
	handlers[1] = enqueueKeyboardEvents

	var wg sync.WaitGroup
	for i, dev := range devices {
		if *grab {
			if err := dev.Grab(); err != nil {
				fmt.Fprintln(os.Stderr, "grab:", err)
				dev.Close()
				continue
			}
			defer dev.Ungrab()
		}
		name, _ := dev.Name()
		path := dev.Path()
		log.Printf("%s (%q)\n", path, name)
		log.Printf("Supported Types and Codes:")
		types, _ := dev.CapableTypes()
		for _, typ := range types {
			log.Printf("  %v", typ)
			codes, _ := dev.CapableCodes(typ)
			for _, code := range codes {
				log.Printf("    : %s", evdev.CodeName(typ, code))
			}
		}

		wg.Add(1)
		go func(d *evdev.Device) {
			defer wg.Done()
			defer d.Close()
			handlers[i](d, queue)
			//monitor(d)
		}(dev)
	}
	fmt.Println("— press Ctrl-C to stop —")
	queueMonitor(queue)
	wg.Wait()
}

type InputHandler func(dev *evdev.Device, queue event.EventQueue)

// openDevices opens the given paths, or every readable device when paths is empty.
func openDevices() (mouseDev, keyDev *evdev.Device, err error) {
	paths, err := evdev.ListDevicePaths()
	if err != nil {
		return nil, nil, fmt.Errorf("ListDevicePaths(): %w", err)
	}
	for _, p := range paths {
		d, err := evdev.Open(p)
		if err != nil {
			return nil, nil, fmt.Errorf("open %s: %w", p, err)
		}
		if ok, _ := d.HasCode(evdev.EV_KEY, evdev.BTN_MOUSE); ok {
			mouseDev = d
			continue
		}
		if ok, _ := d.HasCode(evdev.EV_KEY, evdev.KEY_A); ok {
			keyDev = d
			continue
		}
		d.Close()
	}
	return mouseDev, keyDev, nil
}

func enqueueMouseEvents(d *evdev.Device, queue event.EventQueue) {
	var event mouse.Event

	for {
		ev, err := d.ReadOne()
		if err != nil {
			log.Fatalf("reading on %s: %v", d.Path(), err)
		}
		switch ev.Type {

		case evdev.EV_SYN:
			if ev.Code == evdev.SYN_REPORT {
				event.Modifiers = modifiers
				queue <- event
				if event.Direction == mouse.DirRelease {
					event.Button = mouse.ButtonNone
				}
				event.Direction = mouse.DirNone
				event.X, event.Y = 0, 0
			}

		case evdev.EV_MSC:
			// (nil)

		// All events that have something to do with moving things (e.g. mouse)
		case evdev.EV_REL:
			switch ev.Code {
			case evdev.REL_X:
				event.X = float64(ev.Value)
			case evdev.REL_Y:
				event.Y = float64(ev.Value)
			case evdev.REL_WHEEL:
				if ev.Value > 0 {
					event.Button = mouse.ButtonWheelDown
				} else if ev.Value < 0 {
					event.Button = mouse.ButtonWheelUp
				}
				event.Direction = mouse.DirStep
			case evdev.REL_WHEEL_HI_RES:
				// (nil)
				continue
			default:
				log.Printf("EV_REL: unsupported event code: (%d) (%+v)",
					ev.Code, ev)
				continue
			}

		// All events that have something to do with keys or buttons
		case evdev.EV_KEY:
			switch ev.Code {
			case evdev.BTN_LEFT, evdev.BTN_RIGHT, evdev.BTN_MIDDLE:
				switch ev.Code {
				case evdev.BTN_LEFT:
					event.Button = mouse.ButtonLeft
				case evdev.BTN_RIGHT:
					event.Button = mouse.ButtonRight
				case evdev.BTN_MIDDLE:
					event.Button = mouse.ButtonMiddle
				}
				switch ev.Value {
				case 0:
					event.Direction = mouse.DirRelease
				case 1:
					event.Direction = mouse.DirPress
				}
				continue
			}

		// If there are other events, we'd like to know them in order to
		// handle them correctly.
		default:
			log.Printf("unhandled event type: %d (%+v)", ev.Type, ev)
			continue
		}
	}
}

func enqueueKeyboardEvents(d *evdev.Device, queue event.EventQueue) {
	var event key.Event

	for {
		ev, err := d.ReadOne()
		if err != nil {
			log.Fatalf("reading on %s: %v", d.Path(), err)
		}
		switch ev.Type {

		// All event types we know of, but we don't handle them
		case evdev.EV_SYN:
			if ev.Code == evdev.SYN_REPORT && event.Code != 0 {
				event.Modifiers = modifiers
				queue <- event
				if event.Direction == key.DirRelease {
					event.Code = 0
				}
				event.Direction = key.DirNone

			}

		case evdev.EV_MSC:
			// (nil)

		// All events that have something to do with keys or buttons
		case evdev.EV_KEY:
			var mod key.Modifiers

			switch ev.Code {
			case evdev.KEY_LEFTSHIFT, evdev.KEY_RIGHTSHIFT:
				mod = key.ModShift
			case evdev.KEY_LEFTCTRL, evdev.KEY_RIGHTCTRL:
				mod = key.ModControl
			case evdev.KEY_LEFTALT, evdev.KEY_RIGHTALT:
				mod = key.ModAlt
			default:
				event.Code = key.Code(ev.Code)
				event.Modifiers = modifiers
				switch ev.Value {
				case 0:
					event.Direction = key.DirRelease
				case 1:
					event.Direction = key.DirPress
				case 2:
					event.Direction = key.DirRepeat
				}
			}
			switch ev.Value {
			case 0:
				modifiers = modifiers &^ mod
			case 1:
				modifiers = modifiers | mod
			}

		// If there are other events, we'd like to know them in order to
		// handle them correctly.
		default:
			log.Printf("unhandled event type: %d (%+v)", ev.Type, ev)
			continue
		}
	}
}

func queueMonitor(queue event.EventQueue) {
	for ev := range queue {
		switch event := ev.(type) {
		case key.Event, mouse.Event:
			fmt.Printf("%+v\n", event)
		default:
			fmt.Printf("unknown type: %+v\n", event)
		}
	}
}
