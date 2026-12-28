// Package intent parses bounded offline dining constraints.
package intent

import (
	"fmt"
	"regexp"
	"strings"
)

var tabooPatterns = []struct {
	re  *regexp.Regexp
	tag string
}{
	{regexp.MustCompile(`素食|吃素|不要肉|不吃肉|纯素`), "素食"},
	{regexp.MustCompile(`清真`), "清真"},
	{regexp.MustCompile(`(?:不吃|不要|不加|别放|不放|去掉|无|忌|讨厌|过敏|不能吃|不喜欢|不想吃)(?:放|加)?香菜|香菜(?:过敏|不要|不行|也不行)`), "无香菜"},
	{regexp.MustCompile(`(?:不吃|不要|不加|别放|不放|去掉|无|忌)(?:葱蒜|葱|蒜)|(?:葱蒜|葱|蒜)(?:过敏|不要|不行|也不行)`), "无葱蒜"},
}

var categoryHints = []string{
	"麻辣烫", "麻辣香锅", "沙县", "兰州拉面", "黄焖鸡", "奶茶", "咖啡", "汉堡",
	"炸鸡", "披萨", "饺子", "包子", "粥", "面", "米线", "螺蛳粉", "烤肉", "烧烤",
	"水果", "轻食", "沙拉", "炒饭", "盖浇饭", "自选餐", "甜点", "蛋糕", "烧腊",
}

var (
	budget         = regexp.MustCompile(`(?:只有|预算|最多|不超过|不高于|不多于|不超|上限|不贵于)\s*(\d+(?:\.\d+)?)\s*(?:块钱?|元)?`)
	mild           = regexp.MustCompile(`(?:不想吃|不吃|不要|不能吃|不喜欢|不|少|免)(?:太|很|吃)?辣`)
	rating         = regexp.MustCompile(`评分\s*([0-5](?:\.\d+)?)\s*分?|(?:至少\s*)?([0-5](?:\.\d+)?)分以上`)
	rePriceRange   = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*[-到至]\s*(\d+(?:\.\d+)?)\s*(?:元|块钱?)`)
	rePriceMax     = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*(?:元|块钱?)\s*(?:以内|以下|之内)`)
	rePriceMin     = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*(?:元|块钱?)\s*(?:以上|往上)`)
	reDeliveryWant = regexp.MustCompile(`外卖|配送|送餐|跑腿|代取`)
	reHighRating   = regexp.MustCompile(`好吃|推荐|高分|口碑|最好|评分高`)
	reCheap        = regexp.MustCompile(`便宜|实惠|性价比|省钱|不贵`)
)

// AIConditions 解析出的检索条件
type AIConditions struct {
	Allowed     []int `json:"-"`
	DishID      int   `json:"dishId,omitempty"`
	CheaperThan int   `json:"cheaperThan,omitempty"`
	Exclude     int   `json:"exclude,omitempty"`

	PriceMin       *float64 `json:"priceMin"`
	PriceMax       *float64 `json:"priceMax"`
	Taboo          []string `json:"taboo"`
	Keyword        string   `json:"keyword"`
	Mild           bool     `json:"mild,omitempty"`
	RatingMin      float64  `json:"ratingMin,omitempty"`
	WantDelivery   bool     `json:"wantDelivery"`
	WantHighRating bool     `json:"wantHighRating"`
}

func ParseConditions(question string) AIConditions {
	q := question
	if r := []rune(q); len(r) > 500 {
		q = string(r[:500])
	}
	conds := AIConditions{Taboo: []string{}}
	if m := rePriceRange.FindStringSubmatch(q); m != nil {
		min, max := mustFloat(m[1]), mustFloat(m[2])
		conds.PriceMin, conds.PriceMax = &min, &max
	}
	if conds.PriceMin == nil {
		if m := rePriceMax.FindStringSubmatch(q); m != nil {
			v := mustFloat(m[1])
			conds.PriceMax = &v
		}
	}
	if conds.PriceMin == nil && conds.PriceMax == nil {
		if m := rePriceMin.FindStringSubmatch(q); m != nil {
			v := mustFloat(m[1])
			conds.PriceMin = &v
		}
	}
	if m := budget.FindStringSubmatch(q); m != nil && conds.PriceMax == nil {
		v := mustFloat(m[1])
		conds.PriceMax = &v
	}
	conds.Mild = mild.MatchString(q)
	if m := rating.FindStringSubmatch(q); m != nil {
		conds.RatingMin = mustFloat(m[1] + m[2])
	}
	if reCheap.MatchString(q) && conds.PriceMin == nil && conds.PriceMax == nil {
		v := 12.0
		conds.PriceMax = &v
	}
	for _, p := range tabooPatterns {
		if p.re.MatchString(q) {
			conds.Taboo = append(conds.Taboo, p.tag)
		}
	}
	if reDeliveryWant.MatchString(q) {
		conds.WantDelivery = true
	}
	if reHighRating.MatchString(q) {
		conds.WantHighRating = true
	}
	for _, c := range categoryHints {
		if strings.Contains(q, c) {
			conds.Keyword = c
			break
		}
	}
	return conds
}

func mustFloat(s string) float64 {
	var f float64
	_, _ = fmt.Sscanf(s, "%g", &f)
	return f
}
