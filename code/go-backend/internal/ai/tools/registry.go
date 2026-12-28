// Package tools provides a request-scoped, read-only interface to campus data.
package tools

import (
	"context"
	"errors"
	"time"

	"github.com/dafu-shike/go-backend/internal/ai/intent"
	"github.com/dafu-shike/go-backend/internal/ai/retrieval"
	"github.com/dafu-shike/go-backend/internal/store"
)

type Name string

const (
	Dishes      Name = "search_dishes"
	Stations    Name = "search_stations"
	Quotes      Name = "get_review_quotes"
	Dish        Name = "get_dish_detail"
	Station     Name = "get_station_detail"
	Location    Name = "get_canteen_location"
	Favorites   Name = "get_user_favorites"
	Preferences Name = "get_user_taboo_preferences"
	Pet         Name = "get_pet_status"
)

type Args struct {
	ID      int
	Kind    int
	Limit   int
	Filters intent.AIConditions
}
type Registry struct {
	db    retrieval.Reader
	user  int64
	calls []Name
}

func New(db retrieval.Reader, authenticatedUser int64) *Registry {
	return &Registry{db: db, user: authenticatedUser}
}

func (r *Registry) Calls() []Name { return append([]Name(nil), r.calls...) }

var ErrTool = errors.New("只读工具参数无效或调用超过上限")

// Run is called sequentially by the planner. Args deliberately has no user identifier.
func (r *Registry) Run(ctx context.Context, name Name, a Args) ([]store.Row, error) {
	if len(r.calls) >= 8 || a.Limit < 0 || a.Limit > 12 || r.user <= 0 {
		return nil, ErrTool
	}
	r.calls = append(r.calls, name)
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if a.Limit == 0 {
		a.Limit = 3
	}
	switch name {
	case Dishes:
		return retrieval.Dishes(ctx, r.db, a.Limit, a.Filters)
	case Stations:
		return retrieval.Stations(ctx, r.db, a.Limit, a.Filters)
	case Favorites:
		return r.db.RowsContext(ctx, "SELECT subject_type,subject_id FROM favorite WHERE user_id=? ORDER BY created_at DESC LIMIT ?", r.user, a.Limit)
	case Preferences:
		return r.db.RowsContext(ctx, "SELECT p.is_vegetarian,r.type,r.word FROM dietary_profile p LEFT JOIN dietary_restriction r ON r.dietary_profile_id=p.id WHERE p.user_id=? ORDER BY r.id LIMIT ?", r.user, a.Limit)
	case Pet:
		return r.db.RowsContext(ctx, "SELECT props,exp,feed_total FROM pet WHERE user_id=? LIMIT 1", r.user)
	}
	if a.ID <= 0 {
		return nil, ErrTool
	}
	switch name {
	case Quotes:
		if a.Kind < 0 || a.Kind > 1 || a.Limit > 3 {
			return nil, ErrTool
		}
		return r.db.RowsContext(ctx, "SELECT overall_score,LEFT(content,80) AS content FROM review WHERE subject_type=? AND subject_id=? AND status=0 ORDER BY up_count DESC,overall_score DESC,id DESC LIMIT ?", a.Kind, a.ID, a.Limit)
	case Dish:
		a.Filters.DishID = a.ID
		return retrieval.Dishes(ctx, r.db, 1, a.Filters)
	case Station:
		return r.db.RowsContext(ctx, "SELECT s.id,s.name,s.canteen_id FROM station s JOIN canteen c ON c.id=s.canteen_id WHERE s.id=? AND s.status<2 AND c.enabled=1 LIMIT 1", a.ID)
	case Location:
		return r.db.RowsContext(ctx, "SELECT id,name,location FROM canteen WHERE id=? AND enabled=1 LIMIT 1", a.ID)
	}
	return nil, ErrTool
}
