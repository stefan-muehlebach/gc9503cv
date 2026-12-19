//go:build ignore

package main

/*
#include <sys/ioctl.h>
#include <linux/fb.h>

struct fb_fix_screeninfo getFixScreenInfo(int fd) {
	struct fb_fix_screeninfo info;
	ioctl(fd, FBIOGET_FSCREENINFO, &info);
	return info;
}

struct fb_var_screeninfo getVarScreenInfo(int fd) {
	struct fb_var_screeninfo info;
	ioctl(fd, FBIOGET_VSCREENINFO, &info);
	return info;
}
*/
import "C"

import (
	"image"
	"image/color"
	"log"
	"os"
)

const (
	fbFileName = "/dev/fb0"
)

// Device represents the frame buffer. It implements the draw.Image interface.
type Device struct {
	file       *os.File
	Pix        []byte
	Stride     int
	Rect       image.Rectangle
	colorModel color.Model
}

// Open expects a framebuffer device as its argument (such as "/dev/fb0"). The
// device will be memory-mapped to a local buffer. Writing to the device changes
// the screen output.
// The returned Device implements the draw.Image interface. This means that you
// can use it to copy to and from other images.
// The only supported color model for the specified frame buffer is RGB565.
// After you are done using the Device, call Close on it to unmap the memory and
// close the framebuffer file.
func Info(deviceFile string) error {
	file, err := os.OpenFile(deviceFile, os.O_RDWR, os.ModeDevice)
	if err != nil {
		return err
	}
	defer file.Close()

	fixInfo := C.getFixScreenInfo(C.int(file.Fd()))
	varInfo := C.getVarScreenInfo(C.int(file.Fd()))

	log.Printf("fixed screen info:")
	//log.Printf("%+v", fixInfo)
	log.Printf("  id          : %s\n", fixInfo.id)
	log.Printf("  smem_start  : 0x%x\n", fixInfo.smem_start)
	log.Printf("  smem_len    : %d\n", fixInfo.smem_len)
	log.Printf("  type        : %d\n", fixInfo._type)
	log.Printf("  type_aux    : %d\n", fixInfo.type_aux)
	log.Printf("  visual      : %d\n", fixInfo.visual)
	log.Printf("  xpanstep    : %d\n", fixInfo.xpanstep)
	log.Printf("  ypanstep    : %d\n", fixInfo.ypanstep)
	log.Printf("  ywrapstep   : %d\n", fixInfo.ywrapstep)
	log.Printf("  line_length : %d\n", fixInfo.line_length)
	log.Printf("  mmio_start  : 0x%x\n", fixInfo.mmio_start)
	log.Printf("  mmio_len    : %d\n", fixInfo.mmio_len)
	log.Printf("  accel       : %d\n", fixInfo.accel)
	log.Printf("  capabilities: %d\n", fixInfo.capabilities)
	log.Printf("  reserved    : %d\n", fixInfo.reserved)

	log.Printf("variable screen info:")
	//log.Printf("%+v", varInfo)
	log.Printf("  xres          : %d\n", varInfo.xres)
	log.Printf("  yres          : %d\n", varInfo.yres)
	log.Printf("  xres_virtual  : %d\n", varInfo.xres_virtual)
	log.Printf("  yres_virtual  : %d\n", varInfo.yres_virtual)
	log.Printf("  xoffset       : %d\n", varInfo.xoffset)
	log.Printf("  yoffset       : %d\n", varInfo.yoffset)
	log.Printf("  bits_per_pixel: %d\n", varInfo.bits_per_pixel)
	log.Printf("  grayscale     : %d\n", varInfo.grayscale)
	log.Printf("  red           : %d\n", varInfo.red)
	log.Printf("  green         : %d\n", varInfo.green)
	log.Printf("  blue          : %d\n", varInfo.blue)
	log.Printf("  transp        : %d\n", varInfo.transp)
	log.Printf("  nonstd        : %d\n", varInfo.nonstd)
	log.Printf("  activate      : %d\n", varInfo.activate)
	log.Printf("  height        : %d\n", varInfo.height)
	log.Printf("  width         : %d\n", varInfo.width)
	log.Printf("  pixclock      : %d\n", varInfo.pixclock)

	return nil
}

func main() {
	Info(fbFileName)
}
