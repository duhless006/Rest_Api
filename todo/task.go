package todo

import "time"

type Library struct {
	Naming        string
	Autor         string
	CountList     int
	IsReading     bool
	TimeAdd       time.Time
	TimeCompleate *time.Time
}

func NewBook(naming string, autor string, countList int) Library {
	return Library{
		Naming:        naming,
		Autor:         autor,
		CountList:     countList,
		IsReading:     false,
		TimeAdd:       time.Now(),
		TimeCompleate: nil,
	}
}

func (l *Library) Compleate() {
	completeTime := time.Now()

	l.IsReading = true
	l.TimeCompleate = &completeTime
}

func (l *Library) Uncomplete() {
	l.IsReading = false
	l.TimeCompleate = nil
}
