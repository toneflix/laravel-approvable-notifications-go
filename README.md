# Laravel Approvable Notifications for Go

A [Laravel Go](https://laravel.com/go) package for database notifications that users interact with: friend requests, access requests, and anything else a third party approves or rejects. It's the Go port of [toneflix/approvable-notifications](https://github.com/toneflix/laravel-approvable-notifications), with the same table, statuses, events and callbacks.

## Requirements

- Go 1.27 or newer
- `go.laravel.com` v0.2

## Installation

```shell
go get github.com/toneflix/laravel-approvable-notifications-go
```

Add the package to `bootstrap/app.go`, and list every model that sends, receives or is referenced by notifications in `Morphs`:

```go
import approvable "github.com/toneflix/laravel-approvable-notifications-go"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{approvable.New()},
		Morphs:   []any{models.User{}, models.School{}},
	}
}
```

The package adds the `approvable_notifications` migration, so `migrate` creates the table with your own migrations.

## Usage

### Sending and receiving

Embed `SendsApprovableNotifications` in models that send notifications and `HasApprovableNotifications` in models that receive them, or `ApprovableNotifiable` for both. Models need an `int64` key.

```go
type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`

	approvable.ApprovableNotifiable
}
```

Send a notification from the sender to the recipient, with optional data and an optional actionable model:

```go
n, err := approvable.Send(r, &sender, &user, "Friend request", "Taylor wants to be your friend",
	approvable.WithData(map[string]any{"icon": "fas fa-info"}),
	approvable.WithActionable(&school),
)
```

### Reading notifications

Each relationship is a model query, newest first, so you can paginate it, count it or fetch it:

```go
notifications, err := approvable.Notifications(&user).Get(r)
unread, err := approvable.UnreadNotifications(&user).Get(r)
approved, err := approvable.ApprovedNotifications(&user).Count(r)
sent, err := approvable.SentNotifications(&sender).Get(r)
```

`ReadNotifications`, `PendingNotifications` and `RejectedNotifications` work the same way, and the `Unread`, `Read`, `OnlyPending`, `OnlyApproved` and `OnlyRejected` scopes filter any notification query.

`Notifier`, `Notifiable` and `Actionable` are `morph_to` relationships, so load them as you would any relationship:

```go
err := model.Load(r, &n, "notifier", "actionable")

sender := n.Notifier.(*models.User)
school := n.Actionable.(*models.School)
```

### Marking notifications

```go
err = n.MarkAsRead(r)
err = n.MarkAsUnread(r)
err = n.MarkAsApproved(r)
err = n.MarkAsRejected(r)
```

`Seen`, `Pending`, `Approved` and `Rejected` report the current state. Wrap a loaded list in `Collection` to mark it at once:

```go
notifications, err := approvable.UnreadNotifications(&user).Get(r)
err = approvable.Collection(notifications).MarkAsRead(r)
```

To mark every matching row in one query, update the query instead. That skips the events and callbacks, and an update can't be ordered, so call `Reorder` first:

```go
_, err := approvable.UnreadNotifications(&user).Reorder().Update(r, db.Values{"read_at": date.Now(r)})
```

### Events and callbacks

Creating a notification dispatches `ApprovableNotificationCreated`, and changing its status dispatches `ApprovableNotificationUpdated`. Both carry the `Notification`, and both wait for any open transaction to commit.

Define the callbacks on your model to run code at the same moments:

```go
func (u *User) NewNotificationCallback(ctx context.Context, n approvable.Notification) error {
	return nil
}

func (u *User) ApprovedNotificationCallback(ctx context.Context, n approvable.Notification) error {
	return nil
}

func (u *User) RejectedNotificationCallback(ctx context.Context, n approvable.Notification) error {
	return nil
}
```

## Mapping from PHP

| PHP | Go |
| --- | --- |
| `SendsApprovableNotifications`, `HasApprovableNotifications`, `ApprovableNotifiable` traits | embedded structs of the same names |
| `$sender->sendApprovableNotification(recipient:, title:, message:, data:, actionable:)` | `approvable.Send(ctx, &sender, &recipient, title, message, approvable.WithData(..), approvable.WithActionable(&m))` |
| `$user->approvableNotifications` and the unread, read, pending, approved and rejected relations | `approvable.Notifications(&user)` and friends, returning queries |
| `$user->approvableSentNotifications` | `approvable.SentNotifications(&user)` |
| `$user->approvableNotifier`, `approvableNotificationActionable` | `approvable.Notifier(ctx, &user)`, `approvable.NotificationActionable(ctx, &m)` |
| `$notification->notifier`, `notifiable`, `actionable` | `Notifier`, `Notifiable`, `Actionable` relationships |
| `markAsRead`, `markAsUnread`, `markAsApproved`, `markAsRejected` | `MarkAsRead` and friends, on a notification or a `Collection` |
| `seen`, `pending`, `approved`, `rejected` attributes | methods of the same names, and keys in the JSON |
| `unread()`, `read()`, `pending()`, `approved()`, `rejected()` scopes | `Unread`, `Read`, `OnlyPending`, `OnlyApproved`, `OnlyRejected` |
| `ApprovableNotificationCreated`, `ApprovableNotificationUpdated` | events of the same names |

### Differences from the PHP package

- Sending to a model that doesn't embed `HasApprovableNotifications` fails to compile, so there's no `InvalidRecipientExeption`.
- The table is always `approvable_notifications`. There's no `approvable-notifications.table_name` config and nothing to publish.
- `status` is a `smallint` rather than a `tinyint`, so it reads the same on every database.
- Callbacks and the `morph_to` relationships only find models listed in `laravel.Options.Morphs`, because Go can't look a type up by name.
- The morph type columns store each model's morph name (`user` for `User`, or its `MorphName()` method) rather than a PHP class name.
- The empty `ApprovableNotifications` facade has no counterpart.

## Testing

```shell
go test ./...
```

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
