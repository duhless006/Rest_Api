package http

import (
	"encoding/json"
	"errors"
	"time"
)

type BookDTO struct {
	Name      string
	Autor     string
	CountList int
}

type CompleteBookDTO struct {
	Complete bool
}

func (b BookDTO) ValideteForAdd() error {
	if b.Name == "" {
		return errors.New("name is empty")
	}
	if b.Autor == "" {
		return errors.New("autor is empty")
	}
	if b.CountList <= 0 {
		return errors.New("negativ list")
	}
	return nil
}

type ErrorDTO struct {
	Massage string
	Time    time.Time
}

func (e ErrorDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "    ")
	if err != nil {
		panic(err)
	}
	return string(b)
}
