package eval

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/dafu-shike/go-backend/internal/ai/intent"
)

func TestGolden(t *testing.T) {
	raw, err := os.ReadFile("../../../../tests/ai-golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Q, Tags, Keyword string
		Min, Max         *float64
		Mild             bool
		Rating           float64
	}
	if err = json.Unmarshal(raw, &cases); err != nil || len(cases) < 30 {
		t.Fatalf("invalid golden set: %v", err)
	}
	for _, c := range cases {
		t.Run(c.Q, func(t *testing.T) {
			got := intent.ParseConditions(c.Q)
			if !reflect.DeepEqual(got.PriceMin, c.Min) || !reflect.DeepEqual(got.PriceMax, c.Max) || strings.Join(got.Taboo, ",") != c.Tags || got.Keyword != c.Keyword || got.Mild != c.Mild || got.RatingMin != c.Rating {
				b, _ := json.Marshal(got)
				t.Fatalf("got %s, want %+v", b, c)
			}
		})
	}
}
