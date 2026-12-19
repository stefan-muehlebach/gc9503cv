package key

import "fmt"

//----------------------------------------------------------------------------

type Event struct {
	Rune      rune
	Code      Code
	Modifiers Modifiers
	Direction Direction
}

type Code uint32

type Modifiers uint32

const (
	ModShift Modifiers = (1 << iota)
	ModControl
	ModAlt
	ModMeta
)

func (m Modifiers) String() string {
	str := ""
	if m&ModShift != 0x00 {
		str += "S"
	} else {
		str += "-"
	}
	if m&ModControl != 0x00 {
		str += "C"
	} else {
		str += "-"
	}
	if m&ModAlt != 0x00 {
		str += "A"
	} else {
		str += "-"
	}
	return str
}

type Direction uint8

const (
	DirNone Direction = iota
	DirPress
	DirRelease
	DirRepeat
)

func (d Direction) String() string {
	switch d {
	case DirNone:
		return "None"
	case DirPress:
		return "Press"
	case DirRelease:
		return "Release"
	case DirRepeat:
		return "Repeat"
	default:
		return fmt.Sprintf("key.Direction(%d)", d)
	}
}
