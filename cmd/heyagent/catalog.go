package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/photos"
	"github.com/Felix-LeeSM/heyagent/internal/photos/objectstore"
	"github.com/Felix-LeeSM/heyagent/personas"
)

func syncCatalog(dir string, write bool) bool {
	root, e := os.OpenRoot(dir)
	if e != nil {
		return false
	}
	defer func() { _ = root.Close() }()
	sheets, err := personas.Load(personas.Japanese)
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	b, err := objectstore.New(os.Getenv("HEYAGENT_OCI_NAMESPACE"), os.Getenv("HEYAGENT_OCI_ACCESS_KEY"), os.Getenv("HEYAGENT_OCI_SECRET_KEY"))
	if write && err != nil {
		return false
	}
	assets := map[string]objectstore.Static{}
	for pass := 0; pass < 2; pass++ {
		if pass == 1 && !write {
			break
		}
		for _, s := range sheets {
			for i, id := range []string{s.Profile.AvatarPhotoID, s.PhotoCatalog[0].PhotoID, s.PhotoCatalog[1].PhotoID} {
				file, e := root.Open(id + ".jpg")
				if e != nil {
					return false
				}
				raw, e := io.ReadAll(io.LimitReader(file, photos.MaxBytes+1))
				_ = file.Close()
				if e != nil {
					return false
				}
				if pass == 0 {
					assets[id], _, err = objectstore.Prepare(s.PersonaID, id, raw, i == 0)
				} else {
					var result objectstore.Static
					result, err = b.SyncPhoto(ctx, s.PersonaID, id, raw, i == 0)
					if result != assets[id] {
						return false
					}
				}
				if err != nil {
					return false
				}
			}
		}
	}
	return json.NewEncoder(os.Stdout).Encode(assets) == nil
}
