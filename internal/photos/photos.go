// Package photos turns the original photos of content/photos into the
// sizes the site serves. It runs once, when the Docker image is built, so
// the server only sends ready-made files.
//
// Every photo is re-encoded, which also removes its metadata (GPS position,
// camera, date) from what visitors can download.
package photos

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Sizes are the variants produced for each photo: the longest side is at
// most this many pixels. Smaller originals are never enlarged.
var Sizes = map[string]int{
	"s": 720,  // grids and cards
	"l": 1800, // project pages and full screen
}

// Info describes a processed photo.
type Info struct {
	W, H    int    // size of the "l" variant, for the aspect ratio
	Version string // short hash of the original, to bust caches
}

// Manifest maps a photo name (as written in the YAML files) to its info.
type Manifest map[string]Info

const manifestName = "manifest.json"

// Build processes the named photos of srcDir into outDir/<size>/<name>.jpg
// and writes outDir/manifest.json.
func Build(srcDir, outDir string, names []string) error {
	for size := range Sizes {
		if err := os.MkdirAll(filepath.Join(outDir, size), 0o755); err != nil {
			return err
		}
	}

	var (
		mu       sync.Mutex
		manifest = Manifest{}
		errs     []error
		wg       sync.WaitGroup
		jobs     = make(chan string)
	)
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for name := range jobs {
				info, err := buildOne(srcDir, outDir, name)
				mu.Lock()
				if err != nil {
					errs = append(errs, fmt.Errorf("%s : %w", name, err))
				} else {
					manifest[name] = info
				}
				mu.Unlock()
			}
		}()
	}
	for _, n := range names {
		jobs <- n
	}
	close(jobs)
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, manifestName), data, 0o644)
}

// BuildDir processes every image file of srcDir. It returns how many.
func BuildDir(srcDir, outDir string) (int, error) {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return 0, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		names = append(names, e.Name())
	}
	return len(names), Build(srcDir, outDir, names)
}

// LoadManifest reads the manifest written by Build.
func LoadManifest(outDir string) (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(outDir, manifestName))
	if err != nil {
		return nil, err
	}
	m := Manifest{}
	return m, json.Unmarshal(data, &m)
}

// OutName is the served file name of a photo: always a .jpg.
func OutName(name string) string {
	return name[:len(name)-len(filepath.Ext(name))] + ".jpg"
}

func buildOne(srcDir, outDir, name string) (Info, error) {
	raw, err := os.ReadFile(filepath.Join(srcDir, name))
	if err != nil {
		return Info{}, err
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Info{}, fmt.Errorf("format d’image non reconnu (utiliser du JPEG ou du PNG) : %w", err)
	}
	orientation := exifOrientation(raw)

	sum := sha256.Sum256(raw)
	info := Info{Version: hex.EncodeToString(sum[:4])}
	for size, max := range Sizes {
		// Rotating after the resize is much cheaper, and gives the same result.
		out := orient(resize(img, max), orientation)
		if size == "l" {
			info.W, info.H = out.Bounds().Dx(), out.Bounds().Dy()
		}
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 82}); err != nil {
			return Info{}, err
		}
		if err := os.WriteFile(filepath.Join(outDir, size, OutName(name)), buf.Bytes(), 0o644); err != nil {
			return Info{}, err
		}
	}
	return info, nil
}

func resize(src image.Image, max int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= max && h <= max {
		// Still copy into an RGBA so the JPEG encoder gets a plain image.
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
		return dst
	}
	if w >= h {
		h, w = h*max/w, max
	} else {
		w, h = w*max/h, max
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

// orient applies an EXIF orientation (1 to 8) so the image displays the
// right way up once the metadata is gone.
func orient(src image.Image, o int) image.Image {
	if o < 2 || o > 8 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch o {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

// exifOrientation returns the EXIF orientation tag of a JPEG, or 1.
func exifOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			return 1
		}
		marker := data[i+1]
		if marker == 0xDA || marker == 0xD9 { // start of scan, end of image
			return 1
		}
		size := int(binary.BigEndian.Uint16(data[i+2:]))
		if size < 2 || i+2+size > len(data) {
			return 1
		}
		seg := data[i+4 : i+2+size]
		if marker == 0xE1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 1
	}
	ifd := int(bo.Uint32(t[4:]))
	if ifd+2 > len(t) {
		return 1
	}
	n := int(bo.Uint16(t[ifd:]))
	for k := 0; k < n; k++ {
		e := ifd + 2 + 12*k
		if e+12 > len(t) {
			return 1
		}
		if bo.Uint16(t[e:]) == 0x0112 {
			v := int(bo.Uint16(t[e+8:]))
			if v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}
