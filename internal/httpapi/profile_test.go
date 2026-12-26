package httpapi

import "testing"

func TestProfile(t *testing.T) {
	t.Parallel()
	for j := 0; j <= 4; j++ {
		for e := 0; e <= 4; e++ {
			p := Profile{Name: "테스트", Handle: "test_1", Japanese: j, English: e}
			if p.Valid() != (j > 0 && j < 4 && e > 0 && e < 4) {
				t.Error(j, e)
			}
		}
	}
}
