package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/dafu-shike/go-backend/internal/ai/intent"
	"github.com/dafu-shike/go-backend/internal/ai/tools"
	"github.com/dafu-shike/go-backend/internal/store"
)

type Observation struct {
	Dishes, Stations []store.Row
	LocalAnswer      string
	Locate           bool
}

func Search(ctx context.Context, r *tools.Registry, q string, c intent.AIConditions, limit int) (Observation, error) {
	var o Observation
	// Personal data stays local. A private query never supplies profile rows to a model.
	if strings.Contains(q, "我的宠物") || strings.Contains(q, "福宝状态") || strings.Contains(q, "还有多少道具") {
		rows, err := r.Run(ctx, tools.Pet, tools.Args{})
		if err != nil {
			return o, err
		}
		o.LocalAnswer = "还没有宠物记录，可以去福宝小屋看看。"
		if len(rows) > 0 {
			o.LocalAnswer = fmt.Sprintf("福宝已被投喂 %d 次，当前经验 %d，还有 %d 个投喂道具。", store.ToInt(rows[0]["feed_total"]), store.ToInt(rows[0]["exp"]), store.ToInt(rows[0]["props"]))
		}
		return o, nil
	}
	if strings.Contains(q, "我的忌口") || strings.Contains(q, "饮食档案") {
		rows, err := r.Run(ctx, tools.Preferences, tools.Args{Limit: 12})
		if err != nil {
			return o, err
		}
		o.LocalAnswer = "没有查到饮食档案，请告诉我需要避开的食材。"
		if len(rows) > 0 {
			o.LocalAnswer = "已找到饮食档案。"
			for _, row := range rows {
				if word, ok := row["word"].(string); ok && word != "" {
					o.LocalAnswer += "请留意档案中记录的忌口或过敏原，点餐前向档口确认配料。"
					break
				}
			}
		}
		return o, nil
	}
	if strings.Contains(q, "我的收藏") || strings.Contains(q, "从收藏") {
		rows, err := r.Run(ctx, tools.Favorites, tools.Args{Limit: 12})
		if err != nil {
			return o, err
		}
		for _, row := range rows {
			id := store.ToInt(row["subject_id"])
			if id <= 0 {
				continue
			}
			if store.ToInt(row["subject_type"]) == 0 {
				c.Allowed = append(c.Allowed, id)
			}
		}
		if len(c.Allowed) == 0 {
			o.LocalAnswer = "最近的收藏里还没有菜品，去菜品详情点一下收藏吧。"
			return o, nil
		}
	}
	args := tools.Args{Filters: c, Limit: limit}
	name := tools.Dishes
	if c.DishID > 0 {
		name = tools.Dish
		args.ID = c.DishID
	}
	var err error
	o.Dishes, err = r.Run(ctx, name, args)
	if err != nil {
		return o, err
	}
	if len(o.Dishes) == 0 && len(c.Allowed) == 0 {
		o.Stations, err = r.Run(ctx, tools.Stations, tools.Args{Filters: c, Limit: 3})
	}
	o.Locate = strings.Contains(q, "在哪") || strings.Contains(q, "怎么走") || strings.Contains(q, "位置")
	return o, err
}
func Location(ctx context.Context, r *tools.Registry, d store.Row) string {
	rows, err := r.Run(ctx, tools.Station, tools.Args{ID: store.ToInt(d["station_id"])})
	if err != nil || len(rows) == 0 {
		return ""
	}
	places, err := r.Run(ctx, tools.Location, tools.Args{ID: store.ToInt(rows[0]["canteen_id"])})
	if err != nil || len(places) == 0 {
		return ""
	}
	if loc, ok := places[0]["location"].(string); ok && loc != "" {
		return "第一项位置：" + loc + "。点推荐卡可在地图上查看。"
	}
	return "点第一张推荐卡，选择「地图找它」查看位置。"
}
