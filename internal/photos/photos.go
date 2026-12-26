package photos

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"strings"

	"golang.org/x/image/draw"
)

const MaxBytes = 4 << 20
const CacheControl = "private, no-cache"

type Images struct {
	Full, Thumbnail []byte
	Width, Height   int
}

var errPhoto = errors.New("invalid JPEG")

func Normalize(raw []byte) (Images, error) {
	if len(raw) > MaxBytes {
		return Images{}, errPhoto
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(raw))
	w, h := cfg.Width, cfg.Height
	if err != nil || min(w, h) < 1 || max(w, h) > 1000 || max(w, h) > 4*min(w, h) {
		return Images{}, errPhoto
	}
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds().Size() != image.Pt(w, h) {
		return Images{}, errPhoto
	}
	encode := func(src image.Image) ([]byte, error) {
		var b bytes.Buffer
		err := jpeg.Encode(&b, src, &jpeg.Options{Quality: 80})
		return b.Bytes(), err
	}
	full, err := encode(img)
	if err != nil {
		return Images{}, errPhoto
	}
	thumb := full
	if side := max(w, h); side > 400 {
		dst := image.NewRGBA(image.Rect(0, 0, (400*w+side/2)/side, (400*h+side/2)/side))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
		thumb, err = encode(dst)
		if err != nil {
			return Images{}, errPhoto
		}
	}
	return Images{full, thumb, w, h}, nil
}

type Source string

const (
	Avatar  Source = "avatar"
	Catalog Source = "persona_catalog"
	Upload  Source = "user_upload"
)

type Photo struct {
	Source             Source
	Owner              int64
	Delivered, Preview bool
}

type Decision int

const (
	Denied Decision = iota
	Fetch
	NotModified
)

func (p Photo) Read(viewer int64, etag, ifNoneMatch string) Decision {
	owner := viewer > 0 && viewer == p.Owner
	switch p.Source {
	case Avatar:
		if viewer <= 0 && !p.Preview {
			return Denied
		}
	case Catalog:
		if !owner || !p.Delivered {
			return Denied
		}
	case Upload:
		if !owner {
			return Denied
		}
	default:
		return Denied
	}
	if strings.TrimSpace(ifNoneMatch) == "*" {
		return NotModified
	}
	for candidate := range strings.SplitSeq(ifNoneMatch, ",") {
		if etag != "" && strings.TrimPrefix(strings.TrimSpace(candidate), "W/") == etag {
			return NotModified
		}
	}
	return Fetch
}
