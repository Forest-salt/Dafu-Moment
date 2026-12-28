package ai

import (
	"context"
	"strings"
	"testing"

	"github.com/dafu-shike/go-backend/internal/ai/intent"
	"github.com/dafu-shike/go-backend/internal/ai/tools"
	"github.com/dafu-shike/go-backend/internal/store"
)

type fixtureDB struct{}

func (fixtureDB) RowsContext(ctx context.Context, query string, args ...interface{}) ([]store.Row, error) {
	switch {
	case strings.Contains(query, "FROM pet"):
		return []store.Row{{"props": 2, "feed_total": 5, "exp": 60}}, nil
	case strings.Contains(query, "FROM station s JOIN"):
		return []store.Row{{"canteen_id": 2}}, nil
	case strings.Contains(query, "FROM canteen WHERE"):
		return []store.Row{{"location": "东门"}}, nil
	default:
		return nil, nil
	}
}
func TestLocalTools(t *testing.T) {
	ctx := context.Background()
	r := tools.New(fixtureDB{}, 1)
	for _, q := range []string{"我的宠物", "我的收藏", "我的忌口"} {
		o, err := Search(ctx, r, q, intent.ParseConditions(q), 6)
		if err != nil || o.LocalAnswer == "" || len(o.Dishes) != 0 {
			t.Fatal(q, err)
		}
	}
	if got := Location(ctx, r, store.Row{"station_id": 4}); !strings.Contains(got, "东门") {
		t.Fatal(got)
	}
	if len(r.Calls()) != 5 {
		t.Fatal(r.Calls())
	}
}
