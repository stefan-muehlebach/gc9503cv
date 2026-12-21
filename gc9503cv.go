package main

import (
	"image"
	"log"
	"os/exec"
	"time"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"

	"github.com/stefan-muehlebach/gc9503cv/framebuffer"
	"github.com/stefan-muehlebach/gc9503cv/geom"
	"github.com/stefan-muehlebach/gc9503cv/iliimg"
)

// Folgende Eintraege sind in der Datei [config.txt] zu machen, damit der
// RaspberryPi den GPIO als Display Parallel Interface (DPI) verwendet.
//
//	dtoverlay=vc4-kms-v3d,noaudio
//	gpio=0-19=a2
//	dtoverlay=vc4-kms-dpi-generic,rgb565
//	dtparam=clock-frequency=24000000,rotate=0
//	dtparam=hactive=480,hsync=5,hbp=20,hfp=20
//	dtparam=vactive=960,vsync=5,vbp=10,vfp=10
//	dtparam=width-mm=55,height-mm=147
const (
	defMOSIPinName = "GPIO20"
	defSCKPinName  = "GPIO21"
	defCSPinName   = "GPIO22"
	defRSTPinName  = "GPIO23"
	defFBDevName   = "/dev/fb0"

	xOffset   = 60
	yOffset   = 0
	longSide  = 960
	shortSide = 480
)

type (
	Point     = geom.Point[float64]
	Rectangle = geom.Rectangle[float64]
	Size      = geom.Point[float64]
)

//----------------------------------------------------------------------------

// Dies ist der Datentyp, welcher fuer die Verbindung zum TFT-Display steht.
// Er enthaelt zum einen die SPI-Verbindung zur Konfiguration des Displays
// und zum anderen eine Verbindung zum Framebuffer, ueber welchen die
// eigentlichen Bilddaten gesendet werden.
type GC9503CV struct {
	mosi, sck, cs, rst gpio.PinIO
	fb                 *framebuffer.Device
	pixBuf             *iliimg.ILIImage
	dispRect, drawRect geom.Rectangle[int]
	offset             geom.Point[int]
	rot                geom.RotationType
}

// Geoeffnet wird die Verbindung zum neuen Monitor (zusammen mit weiteren
// Objekten) durch die Funktion Open(). Mit rot wird die gewuenschte
// Rotation des gesamten Monitors angegeben.
func Open(rot geom.RotationType) *GC9503CV {
	var err error

	d := &GC9503CV{}
	d.rot = rot

	d.dispRect = geom.Rectangle[int]{Max: geom.Point[int]{shortSide, longSide}}
	d.offset = geom.Point[int]{xOffset, yOffset}
	switch d.rot {
	case geom.Rot000, geom.Rot180:
		d.drawRect = geom.Rectangle[int]{
			Max: geom.Point[int]{shortSide - 2*xOffset, longSide - 2*yOffset}}

	case geom.Rot090, geom.Rot270:
		d.drawRect = geom.Rectangle[int]{
			Max: geom.Point[int]{longSide - 2*yOffset, shortSide - 2*xOffset}}
	}
	d.pixBuf = iliimg.NewILIImage(image.Rectangle{
		Max: d.dispRect.Max.Sub(d.offset.Mul(2)).ToInt()})
	d.pixBuf.SetLSBFirst()

	if d.mosi = gpioreg.ByName(defMOSIPinName); d.mosi == nil {
		log.Fatal("mosi: gpio pin not found")
	}
	if d.sck = gpioreg.ByName(defSCKPinName); d.mosi == nil {
		log.Fatal("sck: gpio pin not found")
	}
	if d.cs = gpioreg.ByName(defCSPinName); d.mosi == nil {
		log.Fatal("cs: gpio pin not found")
	}
	if d.rst = gpioreg.ByName(defRSTPinName); d.rst == nil {
		log.Fatal("rst: gpio pin not found")
	}
	d.mosi.Out(gpio.Low)
	d.sck.Out(gpio.Low)
	d.cs.Out(gpio.High)
	d.rst.Out(gpio.High)

	// Oeffnet eine Verbindung zum Device, welches fuer den Framebuffer
	// steht. Die korrekte Konfiguration des Framebuffers muss beim
	// Booten des Systems ueber das Overlay vc4-kms-dpi-generic erfolgen.
	d.fb, err = framebuffer.Open(defFBDevName)
	if err != nil {
		log.Fatal("Couldn't open framebuffer")
	}
	if d.fb.Bounds() != d.dispRect.ToInt() {
		log.Fatal("Framebuffer and Display haven't the same dimensions")
	}

	return d
}

// Schliesst die Verbindung zum Display und gibt allozierte Ressourcen
// wieder frei.
func (d *GC9503CV) Close() {
	d.fb.Close()
}

// Führt die Initialisierung des Displays durch. Im Wesentlichen ist damit
// die Ausfuehrung der Initialisierungssequenz verbunden.
func (d *GC9503CV) Init(hwReset bool) {
	cmd := exec.Command("sudo", "sh", "-c", "echo 0 > /sys/class/vtconsole/vtcon1/bind")
	err := cmd.Run()
	if err != nil {
		log.Printf("sudo failed: %v", err)
	}
	d.Reset(hwReset)
	for _, obj := range initCmds {
		d.Cmd(obj.cmd)
		if len(obj.data) > 0 {
			d.DataArray(obj.data)
		}
		if obj.delay > 0 {
			time.Sleep(time.Duration(obj.delay) * time.Millisecond)
		}
	}
}

// Mit DispBounds werden die Abmessungen des Displays (in Pixeln) als
// Rechteck retourniert. Die Werte sind unabhaengig von einer allfaelligen
// Rotation, da die Rotation nicht hardwareseitig durchgefuehrt werden kann.
func (d *GC9503CV) DispRect() geom.Rectangle[int] {
	return d.dispRect
}

// Mit DrawBounds wird der Zeichenbereich des Displays (in Pixeln) als
// Rechteck retourniert. Die Koordinaten beziehen sich auf den Punkt (0,0)
// des Displays, allfaellige Offsets sind in den Groessenabgaben enthalten.
//func (d *GC9503CV) DrawBounds() geom.Rectangle[int] {
//	return d.drawBounds
//}

// Mit DrawRect schliesslich erhaelt man ein Rechteck, welches dem Zeichen-
// bereich entspricht, aber bei (0,0) beginnt. Fuer alle Verarbeitungen
// mit dem Zeichenbereich sind diese Daten zu verwenden!
func (d *GC9503CV) DrawRect() geom.Rectangle[int] {
	return d.drawRect
}

// Sendet 'cmd' als Befehl via SPI-Bus zum Display.
func (d *GC9503CV) Cmd(cmd uint8) {
	d.cs.Out(gpio.Low)
	d.mosi.Out(gpio.Low)
	d.sck.Out(gpio.Low)
	d.sck.Out(gpio.High)
	d.send(cmd)
	d.cs.Out(gpio.High)
}

// Sendet 'value' als Datenpaket via SPI-Bus zum Display.
func (d *GC9503CV) Data8(value uint8) {
	d.cs.Out(gpio.Low)
	d.mosi.Out(gpio.High)
	d.sck.Out(gpio.Low)
	d.sck.Out(gpio.High)
	d.send(value)
	d.cs.Out(gpio.High)
}

// Sendet das 32 Bit-Wort 'value' als Datenpaket zum Display.
// ACHTUNG: nicht implementiert! Bitte 'Data8()' oder 'DataArray()' verwenden.
func (d *GC9503CV) Data32(value uint32) {
	log.Fatal("Data32() is not implemented yet!")
}

// Sendet die Daten aus dem Slice 'buf' als Daten zum Display. Dies ist bloss
// eine Hilfsfunktion, damit das Senden von Daten aus einem Slice einfacher
// aufzurufen ist und die ganzen Konvertierungen nicht im Hauptprogramm
// sichtbar sind.
func (d *GC9503CV) DataArray(buf []byte) {
	for _, b := range buf {
		d.Data8(b)
	}
}

// Das eigentliche Versenden der Daten erfolgt mit dieser (nicht exportierten)
// Funktion - wie gesagt: "SPI zu Fuss"...
func (d *GC9503CV) send(b byte) {
	for range 8 {
		d.sck.Out(gpio.Low)
		if b&0x80 != 0x00 {
			d.mosi.Out(gpio.High)
		} else {
			d.mosi.Out(gpio.Low)
		}
		d.sck.Out(gpio.High)
		b <<= 1
	}
}

// Reset ist eine Hilfsfunktion, mit welcher sich der Display in einen
// definierten Ausgangszustand versetzen laesst. Unser Display kennt
// Software- und auch Hardware-Reset. Ist hw auf true gesetzt, wird ein
// Hardware-Reset durchgefuehrt, andernfalls ein Software-Reset.
func (d *GC9503CV) Reset(hw bool) {
	if hw {
		d.rst.Out(gpio.Low)
		time.Sleep(120 * time.Millisecond)
		d.rst.Out(gpio.High)
		time.Sleep(120 * time.Millisecond)
	} else {
		d.Cmd(0x01)
		time.Sleep(120 * time.Millisecond)
	}
}

func (d *GC9503CV) Send(img *image.RGBA) {
	d.pixBuf.Convert(img, d.rot)
	for col := range d.dispRect.Dy() {
		srcA, srcB := 2*(col*360), 2*(col*360+360)
		dstA, dstB := 2*(col*480+60), 2*(col*480+420)
		copy(d.fb.Pix[dstA:dstB], d.pixBuf.Pix[srcA:srcB])
	}
}

//func (d *GC9503CV) Send(img *iliimg.ILIImage) {
//	if d.fb.Bounds() != img.Bounds() {
//		log.Fatal("By now, image and screen must have equal size")
//	}
//	copy(d.fb.Pix, img.Pix)
//}

//----------------------------------------------------------------------------

// Die wenigen Befehle des Displays sind als Konstaten hier definiert koennen
// bspw. eingesetzt werden, um den Code etwas lesbarer zu gestalten.
const (
	SLEEPIN  = 0x10
	SLEEPOUT = 0x11
	PARTON   = 0x12
	PARTOFF  = 0x13
	ALLPOFF  = 0x22
	ALLPON   = 0x23
	DISPOFF  = 0x28
	DISPON   = 0x29
	PARTAREA = 0x30
	IDLEOFF  = 0x38
	IDLEON   = 0x39
	PIXFMT   = 0x3A
	EXTCMDEN = 0xF0
	RGBIFCTL = 0xB0
	DISPCTL  = 0xB1
)

// Ueber diese (nicht exportierten) Objekte wird die Initialisierungs-
// sequenz fuer den Display verwaltet.
type cmdSequence struct {
	cmd   byte
	data  []byte
	delay int
}

var (
	initCmds = []cmdSequence{
		{EXTCMDEN, []byte{0x55, 0xAA, 0x52, 0x08, 0x00}, 0},
		{0xF6, []byte{0x5A, 0x87}, 0},
		{0xC1, []byte{0x3F}, 0},
		{0xCD, []byte{0x25}, 0},
		{0xC9, []byte{0x10}, 0},
		{0xF8, []byte{0x8A}, 0},
		{0xAC, []byte{0x45}, 0},
		{0xA7, []byte{0x47}, 0},
		{0xA0, []byte{0xCC}, 0},
		//{0xA0, []byte{0x88}, 0},
		{0x86, []byte{0x99, 0xA3, 0xA3, 0x31}, 0},
		//{0x86, []byte{0x99, 0xA3, 0xA3, 0x51}, 0},
		{0xFA, []byte{0x08, 0x08, 0x00, 0x04}, 0},
		{0xA3, []byte{0x6E}, 0},
		{0xFD, []byte{0x28, 0x3C, 0x00}, 0},
		{0x9A, []byte{0x4a}, 0},
		//{0x9A, []byte{0x4B}, 0},
		{0x9B, []byte{0x22}, 0},
		//{0x9B, []byte{0x4B}, 0},
		{0x82, []byte{0x00, 0x00}, 0},
		//{0x82, []byte{0x20, 0x20}, 0},
		{0x7A, []byte{0x0F, 0x13}, 0},
		{0x7B, []byte{0x0F, 0x13}, 0},
		{0x80, []byte{0x54}, 0},

		//{0xB0, []byte{0x00, 0x0a, 0x0a, 0x0a, 0x0a}, 0}, // RGBIFCTL
		{DISPCTL, []byte{0x33}, 0}, // DISPCTL
		{PIXFMT, []byte{0x60}, 0},  // PIXFMT

		{0x6D, []byte{0x0c, 0x03, 0x1e, 0x02, 0x08, 0x1a, 0x19, 0x03, 0x0d,
			0x0e, 0x0f, 0x10, 0x1E, 0x1E, 0x1E, 0x1E, 0x1E, 0x1E, 0x1E, 0x1E,
			0x11, 0x12, 0x13, 0x14, 0x03, 0x19, 0x1a, 0x07, 0x01, 0x1E, 0x03,
			0x0c}, 0},
		{0x64, []byte{0x38, 0x04, 0x03, 0xc4, 0x03, 0x03, 0x38, 0x02, 0x03,
			0xc6, 0x03, 0x03, 0x2C, 0x7A, 0x2C, 0x7A}, 0},
		{0x65, []byte{0x38, 0x08, 0x03, 0xc0, 0x03, 0x03, 0x38, 0x06, 0x03,
			0xc2, 0x03, 0x03, 0x2C, 0x7A, 0x2C, 0x7A}, 0},
		{0x66, []byte{0x83, 0xd0, 0x03, 0xc4, 0x03, 0x03, 0x83, 0xd0, 0x03,
			0xc4, 0x03, 0x03, 0x2C, 0x7A, 0x2C, 0x7A}, 0},
		{0x60, []byte{0x38, 0x0c, 0x3c, 0x3c, 0x38, 0x0b, 0x3c, 0x3c}, 0},
		{0x61, []byte{0xb3, 0xc4, 0x3c, 0x3c, 0xb3, 0xc4, 0x3c, 0x3c}, 0},
		{0x62, []byte{0xb3, 0xc4, 0x3c, 0x3c, 0xb3, 0xc4, 0x3c, 0x3c}, 0},
		{0x63, []byte{0x38, 0x0a, 0x3c, 0x3c, 0x38, 0x09, 0x3c, 0x3c}, 0},
		{0x68, []byte{0x77, 0x08, 0x0a, 0x08, 0x09, 0x00, 0x00, 0x18, 0x0a,
			0x08, 0x09, 0x00, 0x00}, 0},
		{0x69, []byte{0x14, 0x22, 0x14, 0x22, 0x44, 0x22, 0x08}, 0},
		{0x6B, []byte{0x07}, 0},

		{0xD1, []byte{0x00, 0x00, 0x00, 0x10, 0x00, 0x22, 0x00, 0x2c, 0x00,
			0x2e, 0x00, 0x56, 0x00, 0x58, 0x00, 0x7c, 0x00, 0x9a, 0x00, 0xce,
			0x00, 0xfa, 0x01, 0x4c, 0x01, 0x94, 0x01, 0x96, 0x01, 0xda, 0x02,
			0x32, 0x02, 0x76, 0x02, 0xcc, 0x03, 0x18, 0x03, 0x55, 0x03, 0x6b,
			0x03, 0x9b, 0x03, 0xac, 0x03, 0xb8, 0x03, 0xe0, 0x03, 0xFF}, 0},
		{0xD2, []byte{0x00, 0x00, 0x00, 0x10, 0x00, 0x22, 0x00, 0x2c, 0x00,
			0x2e, 0x00, 0x56, 0x00, 0x58, 0x00, 0x7c, 0x00, 0x9a, 0x00, 0xce,
			0x00, 0xfa, 0x01, 0x4c, 0x01, 0x94, 0x01, 0x96, 0x01, 0xda, 0x02,
			0x32, 0x02, 0x76, 0x02, 0xcc, 0x03, 0x18, 0x03, 0x55, 0x03, 0x6b,
			0x03, 0x9b, 0x03, 0xac, 0x03, 0xb8, 0x03, 0xe0, 0x03, 0xFF}, 0},
		{0xD3, []byte{0x00, 0x00, 0x00, 0x10, 0x00, 0x22, 0x00, 0x2c, 0x00,
			0x2e, 0x00, 0x56, 0x00, 0x58, 0x00, 0x7c, 0x00, 0x9a, 0x00, 0xce,
			0x00, 0xfa, 0x01, 0x4c, 0x01, 0x94, 0x01, 0x96, 0x01, 0xda, 0x02,
			0x32, 0x02, 0x76, 0x02, 0xcc, 0x03, 0x18, 0x03, 0x55, 0x03, 0x6b,
			0x03, 0x9b, 0x03, 0xac, 0x03, 0xb8, 0x03, 0xe0, 0x03, 0xFF}, 0},
		{0xD4, []byte{0x00, 0x00, 0x00, 0x10, 0x00, 0x22, 0x00, 0x2c, 0x00,
			0x2e, 0x00, 0x56, 0x00, 0x58, 0x00, 0x7c, 0x00, 0x9a, 0x00, 0xce,
			0x00, 0xfa, 0x01, 0x4c, 0x01, 0x94, 0x01, 0x96, 0x01, 0xda, 0x02,
			0x32, 0x02, 0x76, 0x02, 0xcc, 0x03, 0x18, 0x03, 0x55, 0x03, 0x6b,
			0x03, 0x9b, 0x03, 0xac, 0x03, 0xb8, 0x03, 0xe0, 0x03, 0xFF}, 0},
		{0xD5, []byte{0x00, 0x00, 0x00, 0x10, 0x00, 0x22, 0x00, 0x2c, 0x00,
			0x2e, 0x00, 0x56, 0x00, 0x58, 0x00, 0x7c, 0x00, 0x9a, 0x00, 0xce,
			0x00, 0xfa, 0x01, 0x4c, 0x01, 0x94, 0x01, 0x96, 0x01, 0xda, 0x02,
			0x32, 0x02, 0x76, 0x02, 0xcc, 0x03, 0x18, 0x03, 0x55, 0x03, 0x6b,
			0x03, 0x9b, 0x03, 0xac, 0x03, 0xb8, 0x03, 0xe0, 0x03, 0xFF}, 0},
		{0xD6, []byte{0x00, 0x00, 0x00, 0x10, 0x00, 0x22, 0x00, 0x2c, 0x00,
			0x2e, 0x00, 0x56, 0x00, 0x58, 0x00, 0x7c, 0x00, 0x9a, 0x00, 0xce,
			0x00, 0xfa, 0x01, 0x4c, 0x01, 0x94, 0x01, 0x96, 0x01, 0xda, 0x02,
			0x32, 0x02, 0x76, 0x02, 0xcc, 0x03, 0x18, 0x03, 0x55, 0x03, 0x6b,
			0x03, 0x9b, 0x03, 0xac, 0x03, 0xb8, 0x03, 0xe0, 0x03, 0xFF}, 0},

		{SLEEPOUT, []byte{0x00}, 120},
		{DISPON, []byte{0x00}, 20},
	}
)
