package mouse

import (
	"fmt"
	"time"

	"github.com/stefan-muehlebach/gc9503cv/event/key"
)

//----------------------------------------------------------------------------

type Event struct {
	Time      time.Time
	X, Y      float64
	Button    Button
	Modifiers key.Modifiers
	Direction Direction
}

type Button int32

const (
	ButtonNone Button = 0

	ButtonLeft Button = (1 << iota)
	ButtonMiddle
	ButtonRight
	ButtonWheelUp
	ButtonWheelDown
)

func (b Button) IsWheel() bool {
	return b&(ButtonWheelUp|ButtonWheelDown) != 0x00
}

func (b Button) String() string {
	switch b {
	case ButtonNone:
		return "None"
	case ButtonLeft:
		return "Left"
	case ButtonMiddle:
		return "Middle"
	case ButtonRight:
		return "Right"
	case ButtonWheelUp:
		return "WheelUp"
	case ButtonWheelDown:
		return "WheelDown"
	default:
		return fmt.Sprintf("mouse.Button(%d)", b)
	}
}

type Direction uint8

const (
	DirNone Direction = iota
	DirPress
	DirRelease
	DirStep
)

func (d Direction) String() string {
	switch d {
	case DirNone:
		return "None"
	case DirPress:
		return "Press"
	case DirRelease:
		return "Release"
	case DirStep:
		return "Step"
	default:
		return fmt.Sprintf("mouse.Direction(%d)", d)
	}
}
