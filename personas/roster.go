package personas

import (
	"embed"
	"errors"

	"github.com/Felix-LeeSM/heyagent/internal/persona"
)

//go:embed *.yaml
var sheets embed.FS

func Load(ids []string) ([]persona.Sheet, error) {
	out := make([]persona.Sheet, 0, len(ids))
	seen := map[string]bool{}
	for _, id := range ids {
		raw, err := sheets.ReadFile(id + ".yaml")
		if err != nil {
			return nil, err
		}
		s, err := persona.Load(raw)
		if err != nil || s.PersonaID != id {
			return nil, errors.New("invalid persona: " + id)
		}
		for _, key := range []string{id, s.Profile.AvatarPhotoID, s.PhotoCatalog[0].PhotoID, s.PhotoCatalog[1].PhotoID} {
			if seen[key] {
				return nil, errors.New("duplicate catalog ID")
			}
			seen[key] = true
		}
		out = append(out, s)
	}
	return out, nil
}

var Japanese = []string{
	"haruka", "ren", "kenji", "aoi", "natsu", "rin", "mina", "sota",
	"yuto", "koharu", "ryo", "akane",
	"hikari", "daiki", "mayu", "takahiro",
	"yumi", "koichi", "chisato", "shigeru",
	"noriko", "masaru", "keiko", "fumio", "sachiko",
	"shiori", "toshio",
}

var English = []string{
	"sam", "claire", "noah", "maya", "liam", "chloe", "ethan", "hannah",
	"milo", "tessa", "diego", "priyanka",
	"owen", "nadia", "mateo", "fiona",
	"david", "mei", "gavin", "rachel",
	"tom", "ingrid", "carlos", "helen", "arthur",
	"beatrice", "rupert",
}
