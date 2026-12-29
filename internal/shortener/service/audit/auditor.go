package audit

import (
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/model"
)

type Observer interface {
	Notify(event model.Event)
}

type Auditor struct {
	observers []Observer
}

func NewAuditor() *Auditor {
	return &Auditor{}
}

// Subscribe добавляет наблюдателя в список подписок.
func (a *Auditor) Subscribe(o Observer) {
	a.observers = append(a.observers, o)
}

// Log отправляет событие аудита всем подписанным наблюдателям.
func (a *Auditor) Log(event model.Event) {
	for _, o := range a.observers {
		o.Notify(event)
	}
}
