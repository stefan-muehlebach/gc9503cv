//go:build ignore

// monitor prints events from evdev devices. Run with privileges:
//
//	sudo go run ./examples/monitor                       # all devices
//	sudo go run ./examples/monitor /dev/input/eventX     # one or more nodes
//	sudo go run ./examples/monitor -grab /dev/input/eventX
//
// With no path arguments it monitors every readable device, which is the easiest
// way to discover which node carries a given input (e.g. a gaming mouse exposes
// several nodes — movement and clicks are on the EV_REL node, not its
// keyboard-emulation node). Each line is prefixed with the source device.
//
// With -grab each device is taken exclusively, so its events go only to this
// program. Be careful grabbing all devices: it captures the keyboard you would
// use to stop the program. Press Ctrl-C to stop.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"

	evdev "github.com/holoplot/go-evdev"

	"github.com/stefan-muehlebach/gc9503cv/event"
	"github.com/stefan-muehlebach/gc9503cv/event/key"
	"github.com/stefan-muehlebach/gc9503cv/event/mouse"
)

var (
	devices   [2]*evdev.InputDevice
	handlers  [2]InputHandler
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
		types := dev.CapableTypes()
		for _, typ := range types {
			log.Printf("  %s", evdev.TypeName(typ))
			codes := dev.CapableEvents(typ)
			for _, code := range codes {
				log.Printf("    : %s", evdev.CodeName(typ, code))
			}
		}

		wg.Add(1)
		go func(d *evdev.InputDevice) {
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

type InputHandler func(dev *evdev.InputDevice, queue event.EventQueue)

// openDevices opens the given paths, or every readable device when paths is empty.
func openDevices() (mouseDev, keyDev *evdev.InputDevice, err error) {
	paths, err := evdev.ListDevicePaths()
	if err != nil {
		return nil, nil, fmt.Errorf("ListDevicePaths(): %w", err)
	}
LOOP:
	for _, p := range paths {
		d, err := evdev.Open(p.Path)
		if err != nil {
			return nil, nil, fmt.Errorf("evdev.Open(%s): %w", p, err)
		}
		events := d.CapableEvents(evdev.EV_KEY)
		for _, ev := range events {
			switch ev {
			case evdev.BTN_MOUSE:
				mouseDev = d
				continue LOOP
			case evdev.KEY_A:
				keyDev = d
				continue LOOP
			}
		}
		d.Close()
	}
	return mouseDev, keyDev, nil
}

func enqueueMouseEvents(d *evdev.InputDevice, queue event.EventQueue) {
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

func enqueueKeyboardEvents(d *evdev.InputDevice, queue event.EventQueue) {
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

/*
func enqueue(d *evdev.InputDevice, queue event.EventQueue) {
	for {
		ev, err := d.ReadOne()
		if err != nil {
			log.Fatalf("reading on %s: %v", d.Path(), err)
		}
		switch ev.Type {
		// All event types we know of, but we don't handle them
		case evdev.EV_SYN:
			if ev.Code == evdev.SYN_REPORT {
				log.Printf("--- SYN_REPORT ---")
			}
			// (nil)
		case evdev.EV_MSC:
			// (nil)

		// All events that have something to do with moving things (e.g. mouse)
		case evdev.EV_REL:
			event := mouse.Event{
				Button:    state.Button,
				Modifiers: state.Modifiers,
				Direction: mouse.DirNone,
			}
			switch ev.Code {
			case evdev.REL_X:
				event.X = float64(ev.Value)
				state.X += event.X
			case evdev.REL_Y:
				event.Y = float64(ev.Value)
				state.Y += event.Y
			case evdev.REL_WHEEL:
				event.X = state.X
				event.Y = state.Y
				if ev.Value > 0 {
					event.Button = mouse.ButtonWheelUp
				} else if ev.Value < 0 {
					event.Button = mouse.ButtonWheelDown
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
			queue <- event

		// All events that have something to do with keys or buttons
		case evdev.EV_KEY:
			switch ev.Code {
			case evdev.BTN_LEFT, evdev.BTN_RIGHT, evdev.BTN_MIDDLE:
				var btn mouse.Button

				event := mouse.Event{
					X: state.X, Y: state.Y,
					Modifiers: state.Modifiers,
				}
				switch ev.Code {
				case evdev.BTN_LEFT:
					btn = mouse.ButtonLeft
				case evdev.BTN_RIGHT:
					btn = mouse.ButtonRight
				case evdev.BTN_MIDDLE:
					btn = mouse.ButtonMiddle
				}
				event.Button = btn
				switch ev.Value {
				case 0:
					event.Direction = mouse.DirRelease
					state.Button = mouse.ButtonNone
				case 1:
					event.Direction = mouse.DirPress
					state.Button = event.Button
				}
				queue <- event
				continue
			case evdev.KEY_LEFTSHIFT, evdev.KEY_RIGHTSHIFT:
				switch ev.Value {
				case 0:
					state.Modifiers = state.Modifiers &^ key.ModShift
				case 1:
					state.Modifiers = state.Modifiers | key.ModShift
				}
				continue
			case evdev.KEY_LEFTCTRL, evdev.KEY_RIGHTCTRL:
				switch ev.Value {
				case 0:
					state.Modifiers = state.Modifiers &^ key.ModControl
				case 1:
					state.Modifiers = state.Modifiers | key.ModControl
				}
				continue
			case evdev.KEY_LEFTALT, evdev.KEY_RIGHTALT:
				switch ev.Value {
				case 0:
					state.Modifiers = state.Modifiers &^ key.ModAlt
				case 1:
					state.Modifiers = state.Modifiers | key.ModAlt
				}
				continue
			default:
				event := key.Event{}
				event.Code = key.Code(ev.Code)
				event.Modifiers = state.Modifiers
				switch ev.Value {
				case 0:
					event.Direction = key.DirRelease
				case 1:
					event.Direction = key.DirPress
				}
				queue <- event
			}
		// If there are other events, we'd like to know them in order to
		// handle them correctly.
		default:
			log.Printf("unhandled event type: %d (%+v)", ev.Type, ev)
			continue
		}
	}
}
*/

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

// monitor reads events from one device until it errors or disappears, printing
// each prefixed with the device's node name.
func monitor(d *evdev.InputDevice) {
	tag := filepath.Base(d.Path())
	for {
		ev, err := d.ReadOne()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				fmt.Fprintf(os.Stderr, "%s: read: %v\n", tag, err)
			}
			return
		}
		fmt.Printf("%-8s %d.%06d  %s\n", tag, ev.Time.Sec, ev.Time.Usec, ev)
	}
}
