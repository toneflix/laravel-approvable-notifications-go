package approvable_test

import (
	"context"
	"sync"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	approvable "github.com/toneflix/laravel-approvable-notifications-go"
)

// callbacks records the callbacks that ran, as the callback's name and the
// notification's title.
var callbacks sync.Map

type User struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	approvable.ApprovableNotifiable
}

func (u *User) NewNotificationCallback(_ context.Context, n approvable.Notification) error {
	callbacks.Store("created:"+*n.Title, true)

	return nil
}

func (u *User) ApprovedNotificationCallback(_ context.Context, n approvable.Notification) error {
	callbacks.Store("approved:"+*n.Title, true)

	return nil
}

func (u *User) RejectedNotificationCallback(_ context.Context, n approvable.Notification) error {
	callbacks.Store("rejected:"+*n.Title, true)

	return nil
}

type School struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

var testMigrations = []db.Migration{
	{Name: "2024_01_01_000000_create_users_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "users", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.Timestamps()
		})
	}},
	{Name: "2024_01_01_000001_create_schools_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "schools", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.Timestamps()
		})
	}},
}

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Packages:   []laravel.Package{approvable.New()},
		Migrations: testMigrations,
		Morphs:     []any{User{}, School{}},
	}, with...)
}

func newUser(t testing.TB, ctx context.Context, name string) *User {
	t.Helper()

	user := User{Name: name}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}

	return &user
}

func ran(callback, title string) bool {
	_, ok := callbacks.Load(callback + ":" + title)

	return ok
}

func must[T any](t testing.TB) func(T, error) T {
	return func(value T, err error) T {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}

		return value
	}
}

func check(t testing.TB, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}
