// Package approvable is a Laravel Go package for database notifications that
// users approve or reject, such as friend or access requests.
//
// It is the Go port of the toneflix/approvable-notifications PHP package.
// Install it with [New] in laravel.Options.Packages, embed
// [SendsApprovableNotifications] and [HasApprovableNotifications] in your
// models, list those models in laravel.Options.Morphs, then send
// notifications:
//
//	n, err := approvable.Send(r, &sender, &user, "Friend request", "Taylor wants to be your friend",
//		approvable.WithData(map[string]any{"icon": "fas fa-info"}))
package approvable

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"github.com/toneflix/laravel-approvable-notifications-go/migrations"
)

// ApprovableNotificationCreated is dispatched after a notification is
// created.
type ApprovableNotificationCreated struct {
	Notification Notification
}

// ApprovableNotificationUpdated is dispatched after a notification's status
// changes.
type ApprovableNotificationUpdated struct {
	Notification Notification
}

// Package installs the notifications table and the listeners that dispatch
// the package events and run the model callbacks.
type Package struct{}

// New returns the package.
func New() *Package {
	return &Package{}
}

// Register installs the package in an application.
func (p *Package) Register(app *laravel.Registrar) error {
	app.Migrations(migrations.All...)
	app.Listeners(laravel.Listen(created), laravel.Listen(updated))

	return nil
}

func created(ctx context.Context, e model.Created[Notification]) error {
	n := e.Model

	if err := event.Dispatch(ctx, ApprovableNotificationCreated{Notification: n}); err != nil {
		return err
	}

	if n.NotifierType == nil || n.NotifierID == nil {
		return nil
	}

	sender, err := model.FindMorph[Sender](ctx, *n.NotifierType, *n.NotifierID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return sender.NewNotificationCallback(ctx, n)
}

func updated(ctx context.Context, e model.Updated[Notification]) error {
	if _, ok := e.Changed("status"); !ok {
		return nil
	}

	n := e.Model

	if err := event.Dispatch(ctx, ApprovableNotificationUpdated{Notification: n}); err != nil {
		return err
	}

	if n.Pending() || n.NotifiableType == nil || n.NotifiableID == nil {
		return nil
	}

	recipient, err := model.FindMorph[Recipient](ctx, *n.NotifiableType, *n.NotifiableID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	if n.Approved() {
		return recipient.ApprovedNotificationCallback(ctx, n)
	}

	return recipient.RejectedNotificationCallback(ctx, n)
}
