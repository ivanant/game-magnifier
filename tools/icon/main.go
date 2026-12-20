// Command icon rasterizes icon.svg into a multi-size Windows icon (icon.ico).
// It is a build-time helper invoked by build.bat; the main program never imports it.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/draw"
)

// iconSizes are the sizes embedded in icon.ico.
var iconSizes = []int{16, 24, 32, 48, 64, 128, 256}

type icoImage struct {
	size int
	dir  []byte // 16-byte ICONDIRENTRY
	data []byte // 32bpp DIB (<=128) or PNG (256)
}

func main() {
	svgPath := flag.String("svg", "icon.svg", "source SVG file")
	icoPath := flag.String("ico", "icon.ico", "output ICO file")
	previewPath := flag.String("preview", "", "optional PNG preview path (256px)")
	flag.Parse()

	svgData, err := os.ReadFile(*svgPath)
	if err != nil {
		fatal(err)
	}

	// Rasterize once at the largest size, then downscale. oksvg/rasterx
	// mis-renders the scaled strokes directly at very small target sizes.
	master, err := rasterize(svgData, iconSizes[len(iconSizes)-1])
	if err != nil {
		fatal(fmt.Errorf("rasterize: %w", err))
	}
	images := make([]icoImage, 0, len(iconSizes))
	for _, size := range iconSizes {
		img := master
		if size != master.Bounds().Dx() {
			img = downscale(master, size)
		}
		var data []byte
		if size >= 256 {
			data, err = encodePNG(img)
			if err == nil && *previewPath != "" {
				err = os.WriteFile(*previewPath, data, 0o644)
			}
		} else {
			data = encodeDIB(img)
		}
		if err != nil {
			fatal(fmt.Errorf("encode %dpx: %w", size, err))
		}
		dir := make([]byte, 16)
		dim := byte(size)
		if size >= 256 {
			dim = 0 // 0 means 256 in ICONDIRENTRY
		}
		dir[0] = dim
		dir[1] = dim
		dir[4] = 1                                 // planes
		binary.LittleEndian.PutUint16(dir[6:], 32) // bit count
		binary.LittleEndian.PutUint32(dir[8:], uint32(len(data)))
		images = append(images, icoImage{size: size, dir: dir, data: data})
	}

	ico := encodeICO(images)
	if err := os.WriteFile(*icoPath, ico, 0o644); err != nil {
		fatal(err)
	}
	fmt.Printf("wrote %s (%d sizes, %d bytes)\n", *icoPath, len(images), len(ico))
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "icon:", err)
	os.Exit(1)
}

// rasterize renders the SVG onto a transparent size x size canvas.
func rasterize(svgData []byte, size int) (*image.RGBA, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(svgData))
	if err != nil {
		return nil, err
	}
	icon.SetTarget(0, 0, float64(size), float64(size))
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, img, img.Bounds())
	dasher := rasterx.NewDasher(size, size, scanner)
	icon.Draw(dasher, 1.0)
	return img, nil
}

func encodePNG(img *image.RGBA) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// downscale resizes the master render with a high-quality filter.
func downscale(src *image.RGBA, size int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

// encodeDIB encodes img as the 32bpp bottom-up DIB (with AND mask) layout used
// by RT_ICON/ICONDIRENTRY. The image is premultiplied RGBA, while icon DIBs
// expect straight alpha, so channels are un-premultiplied.
func encodeDIB(img *image.RGBA) []byte {
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	xor := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		srcY := h - 1 - y // DIB rows are stored bottom-up
		row := xor[y*w*4:]
		for x := 0; x < w; x++ {
			c := img.RGBAAt(x, srcY)
			var r, g, b uint8
			if a := uint32(c.A); a != 0 {
				r = uint8((uint32(c.R)*255 + a/2) / a)
				g = uint8((uint32(c.G)*255 + a/2) / a)
				b = uint8((uint32(c.B)*255 + a/2) / a)
			}
			p := row[x*4:]
			p[0] = b
			p[1] = g
			p[2] = r
			p[3] = c.A
		}
	}
	// 1bpp AND mask: all zero (fully opaque); the alpha channel carries transparency.
	andStride := ((w + 31) / 32) * 4
	andMask := make([]byte, andStride*h)
	buf := make([]byte, 40+len(xor)+len(andMask))
	le := binary.LittleEndian
	le.PutUint32(buf[0:], 40)          // biSize
	le.PutUint32(buf[4:], uint32(w))   // biWidth
	le.PutUint32(buf[8:], uint32(h*2)) // biHeight: XOR + AND masks
	le.PutUint16(buf[12:], 1)          // biPlanes
	le.PutUint16(buf[14:], 32)         // biBitCount
	le.PutUint32(buf[20:], uint32(len(xor)+len(andMask)))
	copy(buf[40:], xor)
	copy(buf[40+len(xor):], andMask)
	return buf
}

func encodeICO(images []icoImage) []byte {
	le := binary.LittleEndian
	offset := 6 + 16*len(images)
	total := offset
	for _, im := range images {
		total += len(im.data)
	}
	buf := make([]byte, total)
	le.PutUint16(buf[2:], 1) // type: icon
	le.PutUint16(buf[4:], uint16(len(images)))
	for i, im := range images {
		entry := buf[6+16*i:]
		copy(entry, im.dir)
		le.PutUint32(entry[12:], uint32(offset))
		copy(buf[offset:], im.data)
		offset += len(im.data)
	}
	return buf
}
