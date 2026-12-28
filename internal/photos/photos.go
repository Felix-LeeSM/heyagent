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
const (
	CacheControl       = "private, no-cache"
	AvatarCacheControl = "private, max-age=86400, stale-while-revalidate=604800"
	PhotoCacheControl  = "private, max-age=3600, immutable"
)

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

// ResizeVariant는 maxSide를 넘는 JPEG만 비율을 유지해 축소하고, 이미 작으면 원본을 그대로 반환한다.
func ResizeVariant(raw []byte, maxSide int) ([]byte, error) {
	if maxSide < 1 || len(raw) > MaxBytes {
		return nil, errPhoto
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(raw))
	if err != nil || min(cfg.Width, cfg.Height) < 1 || max(cfg.Width, cfg.Height) > 1000 {
		return nil, errPhoto
	}
	side := max(cfg.Width, cfg.Height)
	if side <= maxSide {
		return raw, nil
	}
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, errPhoto
	}
	dstW := max(1, (maxSide*cfg.Width+side/2)/side)
	dstH := max(1, (maxSide*cfg.Height+side/2)/side)
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
	var b bytes.Buffer
	if err := jpeg.Encode(&b, dst, &jpeg.Options{Quality: 80}); err != nil {
		return nil, errPhoto
	}
	return b.Bytes(), nil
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
