package main

import (
	"image"

	"github.com/stefan-muehlebach/gc9503cv/geom"
)

// Dieser Typ steht fuer das SPI Interface zum STMPE - dem Touchscreen.
type Mouse struct {
	Pos    geom.Point[int]
	Button MouseButton
	cursor *Cursor
}

// Funktionen
func NewMouse(cursor *Cursor) *Mouse {
	m := &Mouse{}
	m.cursor = cursor
	return m
}

func (m *Mouse) SetCursor(cursor *Cursor) (old *Cursor) {
	old = m.cursor
	m.cursor = cursor
	return
}

func (m *Mouse) Bounds() image.Rectangle {
	orig := m.Pos.Sub(m.cursor.hotspot).ToInt()
	return m.cursor.img.Bounds().Add(orig)
}

func (m *Mouse) Image() image.Image {
	return m.cursor.img
}
