package approvable

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Option sets an optional value of a notification that [Send] creates.
type Option func(n *Notification)

// WithData stores extra data with the notification.
func WithData(data map[string]any) Option {
	return func(n *Notification) {
		n.Data = db.JSON[map[string]any]{V: data}
	}
}

// WithActionable references m from the notification.
func WithActionable[T any](m *T) Option {
	return func(n *Notification) {
		name := model.MorphName[T]()
		id := key(m)
		n.ActionableType = &name
		n.ActionableID = &id
	}
}

// Send stores a notification from sender to recipient.
func Send[S, R any, PS interface {
	*S
	Sender
}, PR interface {
	*R
	Recipient
}](ctx context.Context, sender PS, recipient PR, title, message string, options ...Option) (Notification, error) {
	notifierType, notifierID := model.MorphName[S](), key[S](sender)
	notifiableType, notifiableID := model.MorphName[R](), key[R](recipient)

	n := Notification{
		NotifierType:   &notifierType,
		NotifierID:     &notifierID,
		NotifiableType: &notifiableType,
		NotifiableID:   &notifiableID,
		Title:          &title,
		Message:        &message,
		Data:           db.JSON[map[string]any]{V: map[string]any{}},
	}

	for _, option := range options {
		option(&n)
	}

	if err := model.Create(ctx, &n); err != nil {
		return Notification{}, err
	}

	return n, nil
}

func key[T any](m *T) int64 {
	id, _ := model.Keys([]T{*m})[0].(int64)

	return id
}
