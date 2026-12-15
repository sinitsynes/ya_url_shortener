package audit

import (
	"context"

	"github.com/sinitsynes/ya_url_shortener/internal/model"
)

type Observer interface {
	Notify(ctx context.Context, event model.Event)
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
func (a *Auditor) Log(ctx context.Context, event model.Event) {
	for _, o := range a.observers {
		o.Notify(ctx, event)
	}
}
