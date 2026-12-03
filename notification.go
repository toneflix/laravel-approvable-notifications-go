package approvable

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Status is the state of the action a notification asks its recipient to
// approve or reject.
type Status int16

const (
	Rejected Status = 0
	Pending  Status = 1
	Approved Status = 2
)

// Notification is a notification stored in the approvable_notifications
// table.
type Notification struct {
	ID             int64                   `json:"id"`
	NotifierType   *string                 `json:"-"`
	NotifierID     *int64                  `json:"-"`
	NotifiableType *string                 `json:"-"`
	NotifiableID   *int64                  `json:"-"`
	ActionableType *string                 `json:"-"`
	ActionableID   *int64                  `json:"-"`
	Title          *string                 `json:"title"`
	Message        *string                 `json:"message"`
	Data           db.JSON[map[string]any] `json:"data"`
	Status         Status                  `json:"-" db:",default"`
	ReadAt         *time.Time              `json:"read_at"`
	CreatedAt      *time.Time              `json:"created_at"`
	UpdatedAt      *time.Time              `json:"updated_at"`

	Notifier   Sender     `json:"notifier,omitzero" model:"morph_to"`
	Notifiable Recipient  `json:"notifiable,omitzero" model:"morph_to"`
	Actionable Actionable `json:"actionable,omitzero" model:"morph_to"`
}

// TableName returns the notifications table.
func (Notification) TableName() string {
	return "approvable_notifications"
}

// MarshalJSON adds the seen, pending, rejected and approved flags.
func (n Notification) MarshalJSON() ([]byte, error) {
	type columns Notification

	return json.Marshal(struct {
		columns
		Seen     bool `json:"seen"`
		Pending  bool `json:"pending"`
		Rejected bool `json:"rejected"`
		Approved bool `json:"approved"`
	}{columns(n), n.Seen(), n.Pending(), n.Rejected(), n.Approved()})
}

// Seen reports whether the notification has been read.
func (n *Notification) Seen() bool {
	return n.ReadAt != nil
}

// Pending reports whether the notification is still waiting for a decision.
func (n *Notification) Pending() bool {
	return n.Status == Pending
}

// Approved reports whether the notification has been approved.
func (n *Notification) Approved() bool {
	return n.Status == Approved
}

// Rejected reports whether the notification has been rejected.
func (n *Notification) Rejected() bool {
	return n.Status == Rejected
}

// MarkAsRead marks the notification as read.
func (n *Notification) MarkAsRead(ctx context.Context) error {
	return model.Update(ctx, n, db.Values{"read_at": date.Now(ctx)})
}

// MarkAsUnread marks the notification as unread.
func (n *Notification) MarkAsUnread(ctx context.Context) error {
	return model.Update(ctx, n, db.Values{"read_at": nil})
}

// MarkAsApproved approves the notification's associated action.
func (n *Notification) MarkAsApproved(ctx context.Context) error {
	return n.MarkAs(ctx, Approved)
}

// MarkAsRejected rejects the notification's associated action.
func (n *Notification) MarkAsRejected(ctx context.Context) error {
	return n.MarkAs(ctx, Rejected)
}

// MarkAs sets the notification's status.
func (n *Notification) MarkAs(ctx context.Context, status Status) error {
	return model.Update(ctx, n, db.Values{"status": status})
}

// Unread scopes a query to unread notifications.
func Unread(q *model.Builder[Notification]) *model.Builder[Notification] {
	return q.WhereNull("read_at")
}

// Read scopes a query to read notifications.
func Read(q *model.Builder[Notification]) *model.Builder[Notification] {
	return q.WhereNotNull("read_at")
}

// OnlyPending scopes a query to pending notifications.
func OnlyPending(q *model.Builder[Notification]) *model.Builder[Notification] {
	return q.WhereEq("status", Pending)
}

// OnlyApproved scopes a query to approved notifications.
func OnlyApproved(q *model.Builder[Notification]) *model.Builder[Notification] {
	return q.WhereEq("status", Approved)
}

// OnlyRejected scopes a query to rejected notifications.
func OnlyRejected(q *model.Builder[Notification]) *model.Builder[Notification] {
	return q.WhereEq("status", Rejected)
}

// Collection is a loaded list of notifications.
type Collection []Notification

// MarkAsRead marks every notification as read.
func (c Collection) MarkAsRead(ctx context.Context) error {
	return c.each(func(n *Notification) error { return n.MarkAsRead(ctx) })
}

// MarkAsUnread marks every notification as unread.
func (c Collection) MarkAsUnread(ctx context.Context) error {
	return c.each(func(n *Notification) error { return n.MarkAsUnread(ctx) })
}

// MarkAsApproved approves every notification.
func (c Collection) MarkAsApproved(ctx context.Context) error {
	return c.each(func(n *Notification) error { return n.MarkAsApproved(ctx) })
}

// MarkAsRejected rejects every notification.
func (c Collection) MarkAsRejected(ctx context.Context) error {
	return c.each(func(n *Notification) error { return n.MarkAsRejected(ctx) })
}

func (c Collection) each(mark func(n *Notification) error) error {
	for i := range c {
		if err := mark(&c[i]); err != nil {
			return err
		}
	}

	return nil
}
