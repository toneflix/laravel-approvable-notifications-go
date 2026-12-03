package approvable_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/model"

	approvable "github.com/toneflix/laravel-approvable-notifications-go"
)

func TestCanSendNotifications(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")

	n := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Friend request", "Sender wants to be friends",
		approvable.WithData(map[string]any{"icon": "fas fa-info"})))

	if n.Data.V["icon"] != "fas fa-info" || *n.Title != "Friend request" {
		t.Fatalf("unexpected notification %+v", n)
	}
	if !n.Pending() || n.Seen() {
		t.Fatalf("expected a pending unread notification, got status %d", n.Status)
	}

	stored := must[approvable.Notification](t)(model.Find[approvable.Notification](ctx, n.ID))
	if stored.Data.V["icon"] != "fas fa-info" || !stored.Pending() {
		t.Fatalf("unexpected stored notification %+v", stored)
	}
}

func TestDataDefaultsToAnEmptyObject(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")

	n := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Title", "Message"))
	stored := must[approvable.Notification](t)(model.Find[approvable.Notification](ctx, n.ID))

	if stored.Data.V == nil || len(stored.Data.V) != 0 {
		t.Fatalf("expected an empty object, got %#v", stored.Data.V)
	}
}

func TestCanSendNotificationsWithActionables(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")
	actionable := School{Name: "Toneflix Academy"}
	check(t, model.Create(ctx, &actionable))

	n := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Access request", "Approve access",
		approvable.WithActionable(&actionable)))

	check(t, model.Load(ctx, &n, "notifier", "notifiable", "actionable"))

	if got, ok := n.Actionable.(*School); !ok || got.ID != actionable.ID {
		t.Fatalf("expected the school, got %#v", n.Actionable)
	}
	if got, ok := n.Notifier.(*User); !ok || got.ID != sender.ID {
		t.Fatalf("expected the sender, got %#v", n.Notifier)
	}
	if got, ok := n.Notifiable.(*User); !ok || got.ID != recipient.ID {
		t.Fatalf("expected the recipient, got %#v", n.Notifiable)
	}
}

func TestCanApproveRejectAndReadNotifications(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")

	n := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Title", "Message"))

	check(t, n.MarkAsRejected(ctx))
	if !n.Rejected() {
		t.Fatal("expected the notification to be rejected")
	}

	check(t, n.MarkAsApproved(ctx))
	check(t, n.MarkAsRead(ctx))
	if !n.Approved() || !n.Seen() {
		t.Fatal("expected the notification to be approved and read")
	}

	check(t, n.MarkAsUnread(ctx))

	stored := must[approvable.Notification](t)(model.Find[approvable.Notification](ctx, n.ID))
	if !stored.Approved() || stored.Seen() {
		t.Fatalf("expected an approved unread notification, got %+v", stored)
	}
}

func TestCanBatchMarkNotifications(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")

	for range 5 {
		must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Title", "Message"))
	}

	notifications := approvable.Collection(must[[]approvable.Notification](t)(approvable.Notifications(recipient).Get(ctx)))

	count := func(q *model.Builder[approvable.Notification]) int {
		t.Helper()

		return must[int](t)(q.Count(ctx))
	}

	check(t, notifications.MarkAsApproved(ctx))
	if got := count(approvable.ApprovedNotifications(recipient)); got != 5 {
		t.Fatalf("expected 5 approved notifications, got %d", got)
	}

	check(t, notifications.MarkAsRejected(ctx))
	if got := count(approvable.RejectedNotifications(recipient)); got != 5 {
		t.Fatalf("expected 5 rejected notifications, got %d", got)
	}

	check(t, notifications.MarkAsRead(ctx))
	if got := count(approvable.ReadNotifications(recipient)); got != 5 {
		t.Fatalf("expected 5 read notifications, got %d", got)
	}

	check(t, notifications.MarkAsUnread(ctx))
	if got := count(approvable.UnreadNotifications(recipient)); got != 5 {
		t.Fatalf("expected 5 unread notifications, got %d", got)
	}
}

func TestCanAccessNotificationsByState(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender, other := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender"), newUser(t, ctx, "Other")

	for _, status := range []approvable.Status{approvable.Pending, approvable.Approved, approvable.Approved, approvable.Rejected} {
		n := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Title", "Message"))
		check(t, n.MarkAs(ctx, status))
	}

	must[approvable.Notification](t)(approvable.Send(ctx, sender, other, "Title", "Message"))

	for _, c := range []struct {
		name  string
		query *model.Builder[approvable.Notification]
		want  int
	}{
		{"all", approvable.Notifications(recipient), 4},
		{"unread", approvable.UnreadNotifications(recipient), 4},
		{"read", approvable.ReadNotifications(recipient), 0},
		{"pending", approvable.PendingNotifications(recipient), 1},
		{"approved", approvable.ApprovedNotifications(recipient), 2},
		{"rejected", approvable.RejectedNotifications(recipient), 1},
	} {
		if got := must[int](t)(c.query.Count(ctx)); got != c.want {
			t.Errorf("%s: expected %d, got %d", c.name, c.want, got)
		}
	}
}

func TestNotificationsAreListedNewestFirst(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")

	first := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "First", "Message"))
	second := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Second", "Message"))

	notifications := must[[]approvable.Notification](t)(approvable.Notifications(recipient).Get(ctx))
	if len(notifications) != 2 || notifications[0].ID != second.ID || notifications[1].ID != first.ID {
		t.Fatalf("expected the newest notification first, got %+v", notifications)
	}
}

func TestTheUpdatedEventIsDispatched(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")
	n := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Title", "Message"))
	dispatched := eventtest.New(client, eventtest.Only(approvable.ApprovableNotificationUpdated{}))

	check(t, n.MarkAsRead(ctx))
	dispatched.AssertNotDispatched[approvable.ApprovableNotificationUpdated]()

	check(t, n.MarkAsApproved(ctx))
	dispatched.AssertDispatched(func(e approvable.ApprovableNotificationUpdated) bool {
		return e.Notification.Approved()
	})
}

func TestTheCreatedEventIsDispatched(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")
	dispatched := eventtest.New(client, eventtest.Only(approvable.ApprovableNotificationCreated{}))

	must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Title", "Message"))

	dispatched.AssertDispatched(func(e approvable.ApprovableNotificationCreated) bool {
		return !e.Notification.Seen()
	})
}

func TestTheModelCallbacksRun(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")

	approved := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Callback approved", "Message"))
	rejected := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Callback rejected", "Message"))

	check(t, approved.MarkAsApproved(ctx))
	check(t, rejected.MarkAsRejected(ctx))

	for _, want := range [][2]string{
		{"created", "Callback approved"},
		{"created", "Callback rejected"},
		{"approved", "Callback approved"},
		{"rejected", "Callback rejected"},
	} {
		if !ran(want[0], want[1]) {
			t.Errorf("expected the %s callback to run for %q", want[0], want[1])
		}
	}

	if ran("rejected", "Callback approved") {
		t.Error("the rejected callback ran for an approved notification")
	}
}

func TestCanReadNotificationRelationsFromTheSenderAndTheActionable(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender, actionable := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender"), newUser(t, ctx, "Actionable")

	n := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Title", "Message",
		approvable.WithActionable(actionable)))

	sent := must[approvable.Notification](t)(approvable.SentNotifications(sender).First(ctx))
	notifier := must[approvable.Notification](t)(approvable.Notifier(ctx, sender))
	acting := must[approvable.Notification](t)(approvable.NotificationActionable(ctx, actionable))

	if sent.ID != n.ID || notifier.ID != n.ID || acting.ID != n.ID {
		t.Fatalf("expected notification %d, got %d, %d and %d", n.ID, sent.ID, notifier.ID, acting.ID)
	}
}

func TestAQueryMarksEveryRowAtOnce(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")

	for range 3 {
		must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Title", "Message"))
	}

	marked := must[int64](t)(approvable.UnreadNotifications(recipient).Reorder().Update(ctx, db.Values{"read_at": db.Raw("CURRENT_TIMESTAMP")}))
	if marked != 3 {
		t.Fatalf("expected 3 marked notifications, got %d", marked)
	}
}

func TestSerializationHidesTheMorphColumnsAndAddsTheFlags(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	recipient, sender := newUser(t, ctx, "Recipient"), newUser(t, ctx, "Sender")

	n := must[approvable.Notification](t)(approvable.Send(ctx, sender, recipient, "Title", "Message"))

	var got map[string]any
	check(t, json.Unmarshal(must[[]byte](t)(json.Marshal(n)), &got))

	if got["title"] != "Title" || got["pending"] != true || got["seen"] != false {
		t.Fatalf("unexpected JSON %v", got)
	}
	for _, hidden := range []string{"status", "notifier_id", "notifiable_type", "NotifierID"} {
		if _, ok := got[hidden]; ok {
			t.Errorf("expected %s to be hidden", hidden)
		}
	}
}
