package photos

import (
	"bytes"
	"image"
	"image/jpeg"
	"testing"
)

func fixture(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestNormalize(t *testing.T) {
	t.Parallel()
	for _, size := range [][4]int{{1000, 500, 400, 200}, {300, 900, 133, 400}, {100, 60, 100, 60}} {
		raw := fixture(t, size[0], size[1])
		tagged := append([]byte{255, 216, 255, 225, 0, 11}, []byte("Exif\x00\x00GPS")...)
		tagged = append(tagged, raw[2:]...)
		out, err := Normalize(tagged)
		if err != nil {
			t.Fatal(err)
		}
		for i, data := range [][]byte{out.Full, out.Thumbnail} {
			img, err := jpeg.Decode(bytes.NewReader(data))
			if err != nil || bytes.Contains(data, []byte("GPS")) || img.Bounds() != image.Rect(0, 0, size[i*2], size[i*2+1]) {
				t.Fatalf("size %v rendition %d", size, i)
			}
		}
	}
	for _, bad := range [][]byte{nil, fixture(t, 1001, 500), fixture(t, 4, 21), fixture(t, 50, 50)[:80], make([]byte, 5<<20)} {
		if _, err := Normalize(bad); err == nil {
			t.Error("invalid JPEG accepted")
		}
	}
}

func TestConditionalAccess(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		photo  Photo
		viewer int64
		ok     bool
	}{
		{Photo{Source: Avatar}, 0, false}, {Photo{Source: Avatar, Preview: true}, 0, true}, {Photo{Source: Avatar}, 2, true},
		{Photo{Source: Catalog, Owner: 1}, 1, false}, {Photo{Source: Catalog, Owner: 1, Delivered: true}, 1, true},
		{Photo{Source: Catalog, Owner: 1, Delivered: true}, 2, false}, {Photo{Source: Upload, Owner: 1}, 1, true},
		{Photo{Source: Upload, Owner: 1, Preview: true}, 2, false}, {Photo{Source: Upload}, 0, false}, {Photo{}, 1, false},
	} {
		for _, tag := range []string{"", `"v1"`, `W/"v1"`, "*", `"v2", "v1"`} {
			want := Denied
			if tc.ok {
				want = Fetch
				if tag != "" {
					want = NotModified
				}
			}
			if got := tc.photo.Read(tc.viewer, `"v1"`, tag); got != want {
				t.Error(tc, tag, got)
			}
		}
	}
}

func TestBoundaries(t *testing.T) {
	t.Parallel()
	raw := fixture(t, 1000, 250)
	padded := append(raw, make([]byte, (4<<20)-len(raw))...)
	if _, err := Normalize(padded); err != nil {
		t.Fatal(err)
	}
	if _, err := Normalize(append(padded, 0)); err == nil {
		t.Fatal("over 4 MiB")
	}
	p := Photo{Source: Upload, Owner: 1}
	if p.Read(1, `"v1"`, `"old"`) != Fetch || p.Read(2, `"v1"`, `"old"`) != Denied {
		t.Fatal("nonmatching tag")
	}
}
