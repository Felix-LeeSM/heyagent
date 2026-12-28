package personas

import (
	"errors"

	"github.com/Felix-LeeSM/heyagent/internal/persona"
)

func All() ([]persona.Sheet, error) {
	ids := make([]string, 0, len(Japanese)+len(English))
	ids = append(ids, Japanese...)
	ids = append(ids, English...)
	sheets, err := Load(ids)
	if err != nil {
		return nil, err
	}
	if len(sheets) != len(ids) {
		return nil, errors.New("invalid roster")
	}
	return sheets, nil
}
