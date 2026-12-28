package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/dafu-shike/go-backend/internal/store"
)

type capture struct{ t *testing.T }

func (c capture) RowsContext(ctx context.Context, q string, args ...interface{}) ([]store.Row, error) {
	if _, ok := ctx.Deadline(); !ok || !strings.HasPrefix(q, "SELECT ") || args[0] != int64(75) {
		c.t.Fatalf("invalid scope %s", q)
	}
	return nil, nil
}

func TestScopeAndQuota(t *testing.T) {
	ctx := context.Background()
	r := New(capture{t}, 75)
	for _, name := range []Name{Favorites, Pet, Preferences, Pet, Pet, Pet, Pet, Pet} {
		if _, e := r.Run(ctx, name, Args{}); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := r.Run(ctx, Pet, Args{}); e == nil {
		t.Fatal("quota")
	}
	for _, name := range []Name{Dish, Location, Station, Quotes, "post_review"} {
		if _, e := New(nil, 1).Run(ctx, name, Args{}); e == nil {
			t.Fatal(name)
		}
	}
	if _, e := New(nil, 0).Run(ctx, Pet, Args{}); e == nil {
		t.Fatal("anonymous")
	}
}
