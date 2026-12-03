package approvable

import (
	"context"

	"go.laravel.com/model"
)

// Sender is a model that sends approvable notifications. Embed
// [SendsApprovableNotifications] in a model to implement it.
type Sender interface {
	sendsApprovableNotifications()
	NewNotificationCallback(ctx context.Context, notification Notification) error
}

// Recipient is a model that receives approvable notifications. Embed
// [HasApprovableNotifications] in a model to implement it.
type Recipient interface {
	hasApprovableNotifications()
	ApprovedNotificationCallback(ctx context.Context, notification Notification) error
	RejectedNotificationCallback(ctx context.Context, notification Notification) error
}

// Actionable is any model a notification references.
type Actionable interface{}

// SendsApprovableNotifications makes the model that embeds it a [Sender].
// Define NewNotificationCallback on the model to run code after it sends a
// notification.
type SendsApprovableNotifications struct{}

func (SendsApprovableNotifications) sendsApprovableNotifications() {}

// NewNotificationCallback runs after the model sends a notification.
func (SendsApprovableNotifications) NewNotificationCallback(context.Context, Notification) error {
	return nil
}

// HasApprovableNotifications makes the model that embeds it a [Recipient].
// Define ApprovedNotificationCallback and RejectedNotificationCallback on the
// model to run code after one of its notifications is approved or rejected.
type HasApprovableNotifications struct{}

func (HasApprovableNotifications) hasApprovableNotifications() {}

// ApprovedNotificationCallback runs after one of the model's notifications
// is approved.
func (HasApprovableNotifications) ApprovedNotificationCallback(context.Context, Notification) error {
	return nil
}

// RejectedNotificationCallback runs after one of the model's notifications
// is rejected.
func (HasApprovableNotifications) RejectedNotificationCallback(context.Context, Notification) error {
	return nil
}

// ApprovableNotifiable makes the model that embeds it both a [Sender] and a
// [Recipient].
type ApprovableNotifiable struct {
	SendsApprovableNotifications
	HasApprovableNotifications
}

// Notifications returns a query of the notifications m received, newest
// first.
func Notifications[T any, P interface {
	*T
	Recipient
}](m P) *model.Builder[Notification] {
	return latest(morphed[T]("notifiable", m))
}

// UnreadNotifications returns a query of m's unread notifications.
func UnreadNotifications[T any, P interface {
	*T
	Recipient
}](m P) *model.Builder[Notification] {
	return Notifications(m).Scope(Unread)
}

// ReadNotifications returns a query of m's read notifications.
func ReadNotifications[T any, P interface {
	*T
	Recipient
}](m P) *model.Builder[Notification] {
	return Notifications(m).Scope(Read)
}

// PendingNotifications returns a query of m's pending notifications.
func PendingNotifications[T any, P interface {
	*T
	Recipient
}](m P) *model.Builder[Notification] {
	return Notifications(m).Scope(OnlyPending)
}

// ApprovedNotifications returns a query of m's approved notifications.
func ApprovedNotifications[T any, P interface {
	*T
	Recipient
}](m P) *model.Builder[Notification] {
	return Notifications(m).Scope(OnlyApproved)
}

// RejectedNotifications returns a query of m's rejected notifications.
func RejectedNotifications[T any, P interface {
	*T
	Recipient
}](m P) *model.Builder[Notification] {
	return Notifications(m).Scope(OnlyRejected)
}

// SentNotifications returns a query of the notifications m sent, newest
// first.
func SentNotifications[T any, P interface {
	*T
	Sender
}](m P) *model.Builder[Notification] {
	return latest(morphed[T]("notifier", m))
}

// Notifier returns a notification that m sent.
func Notifier[T any](ctx context.Context, m *T) (Notification, error) {
	return morphed[T]("notifier", m).First(ctx)
}

// NotificationActionable returns a notification that references m as its
// actionable.
func NotificationActionable[T any](ctx context.Context, m *T) (Notification, error) {
	return morphed[T]("actionable", m).First(ctx)
}

func morphed[T any](relation string, m *T) *model.Builder[Notification] {
	return model.Query[Notification]().
		WhereEq(relation+"_type", model.MorphName[T]()).
		WhereEq(relation+"_id", model.Keys([]T{*m})[0])
}

func latest(q *model.Builder[Notification]) *model.Builder[Notification] {
	return q.Latest("created_at").OrderByDesc("id")
}
