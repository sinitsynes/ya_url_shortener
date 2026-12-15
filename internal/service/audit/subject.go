package audit

import (
	"context"

	"ya_url_shortener/internal/model"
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

func (a *Auditor) Subscribe(o Observer) {
	a.observers = append(a.observers, o)
}

func (a *Auditor) Log(ctx context.Context, event model.Event) {
	for _, o := range a.observers {
		o.Notify(ctx, event)
	}
}
