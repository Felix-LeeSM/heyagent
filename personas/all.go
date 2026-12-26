package personas

import (
	"errors"

	"github.com/Felix-LeeSM/heyagent/internal/persona"
)

func All() ([16]persona.Sheet, error) {
	var roster [16]persona.Sheet
	ids := append([]string{}, Japanese...)
	ids = append(ids, "sam", "claire", "noah", "maya", "liam", "chloe", "ethan", "hannah")
	sheets, err := Load(ids)
	if err != nil {
		return roster, err
	}
	if len(sheets) != len(roster) {
		return roster, errors.New("invalid roster")
	}
	copy(roster[:], sheets)
	return roster, nil
}
