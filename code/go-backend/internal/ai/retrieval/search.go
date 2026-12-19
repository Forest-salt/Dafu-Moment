// Package retrieval applies hard constraints before recommendation.
package retrieval

import (
	"context"
	"strings"

	"github.com/dafu-shike/go-backend/internal/ai/intent"
	"github.com/dafu-shike/go-backend/internal/store"
)

type Reader interface {
	RowsContext(context.Context, string, ...interface{}) ([]store.Row, error)
}

func Search(ctx context.Context, db Reader, limit int, conds intent.AIConditions) ([]store.Row, []store.Row, error) {
	dishes, err := Dishes(ctx, db, limit, conds)
	if err != nil || len(dishes) > 0 {
		return dishes, nil, err
	}
	stations, err := Stations(ctx, db, 3, conds)
	return dishes, stations, err
}

func Dishes(ctx context.Context, db Reader, limit int, conds intent.AIConditions) ([]store.Row, error) {
	where := []string{"d.status = 0", "s.status < 2", "c.enabled = 1", "sm.review_count > 0"}
	params := []interface{}{}
	if len(conds.Allowed) > 0 {
		where = append(where, "d.id IN ("+strings.TrimSuffix(strings.Repeat("?,", len(conds.Allowed)), ",")+")")
		for _, id := range conds.Allowed {
			params = append(params, id)
		}
	}
	if conds.DishID > 0 {
		where = append(where, "d.id=?")
		params = append(params, conds.DishID)
	}
	if conds.Exclude > 0 {
		where = append(where, "d.id<>?")
		params = append(params, conds.Exclude)
	}
	if conds.CheaperThan > 0 {
		where = append(where, "d.price < (SELECT price FROM dish WHERE id=? AND status=0)")
		params = append(params, conds.CheaperThan)
	}

	if conds.PriceMin != nil {
		where = append(where, "d.price >= ?")
		params = append(params, *conds.PriceMin)
	}
	if conds.PriceMax != nil {
		where = append(where, "d.price <= ?")
		params = append(params, *conds.PriceMax)
	}
	if conds.Keyword != "" {
		where = append(where, "(d.name LIKE ? OR s.name LIKE ? OR s.category LIKE ? OR d.taste_tags LIKE ? OR EXISTS (SELECT 1 FROM review rv WHERE rv.status=0 AND rv.subject_type=0 AND rv.subject_id=d.id AND rv.content LIKE ?))")
		like := "%" + conds.Keyword + "%"
		params = append(params, like, like, like, like, like)
	}
	for _, t := range conds.Taboo {
		where = append(where, `FIND_IN_SET(?, REPLACE(REPLACE(d.taboo_tags, " ", ""), "，", ",")) > 0`)
		params = append(params, t)
	}
	if conds.Mild {
		where = append(where, "d.taste_tags LIKE ? AND d.taste_tags NOT LIKE ? AND d.name NOT LIKE ?")
		params = append(params, "%清淡%", "%辣%", "%辣%")
	}
	if conds.RatingMin > 0 {
		where = append(where, "sm.rating_avg >= ?")
		params = append(params, conds.RatingMin)
	}
	if conds.WantDelivery {
		where = append(where, "c.type > 0")
	}
	dishes, err := db.RowsContext(ctx,
		`SELECT d.id, d.name, d.price, d.taste_tags, d.taboo_tags, s.id AS station_id, s.name AS station_name,
                c.id AS canteen_id, c.name AS canteen_name, c.type, c.avg_price,
                sm.rating_avg, sm.review_count
         FROM dish d
         JOIN station s ON s.id = d.station_id
         JOIN canteen c ON c.id = s.canteen_id
         JOIN review_summary sm ON sm.subject_type = 0 AND sm.subject_id = d.id
         WHERE `+strings.Join(where, " AND ")+`
         ORDER BY sm.rating_avg DESC, sm.review_count DESC, d.id ASC
         LIMIT ?`, append(params, limit)...)
	if err != nil {
		return nil, err
	}
	// Keep the highest-ranked dish per station, preserving stable SQL order.
	seen := map[int]bool{}
	unique := dishes[:0]
	for _, dish := range dishes {
		id := store.ToInt(dish["station_id"])
		if !seen[id] {
			seen[id] = true
			unique = append(unique, dish)
		}
	}
	dishes = unique
	return dishes, nil
}

func Stations(ctx context.Context, db Reader, limit int, c intent.AIConditions) ([]store.Row, error) {
	// A station alone cannot prove a price or dietary constraint.
	if len(c.Allowed) > 0 || c.PriceMin != nil || c.PriceMax != nil || len(c.Taboo) > 0 || c.Mild || c.RatingMin > 0 || c.WantDelivery || c.Keyword != "" || c.DishID > 0 || c.CheaperThan > 0 || c.Exclude > 0 {
		return nil, nil
	}
	return db.RowsContext(ctx,
		`SELECT s.id, s.name, s.category, c.id AS canteen_id, c.name AS canteen_name, c.type,
                    sm.rating_avg, sm.review_count
             FROM station s
             JOIN canteen c ON c.id = s.canteen_id
             JOIN review_summary sm ON sm.subject_type = 1 AND sm.subject_id = s.id
             WHERE s.status < 2 AND c.enabled = 1 AND sm.review_count > 0
             ORDER BY sm.rating_avg DESC, sm.review_count DESC, s.id ASC LIMIT ?`, limit)
}
