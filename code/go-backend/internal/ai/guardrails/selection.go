// Package guardrails constrains model output to references into trusted results.
package guardrails

import (
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
)

var private = regexp.MustCompile(`(?i)(?:[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}|(?:sk-|bearer\s+)[a-z0-9_-]+|[0-9]{8,}|https?://[^\s]+)`)

func Redact(s string) string { return private.ReplaceAllString(s, "[已隐藏]") }

var ErrSelection = errors.New("推荐编号校验未通过")

// Select accepts only distinct one-based indices. No model-authored fact is rendered.
func Select(raw string, n int) ([]int, error) {
	if n < 1 || len(raw) > 256 {
		return nil, ErrSelection
	}
	var out struct {
		Picks []int `json:"picks"`
	}
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&out) != nil || d.Decode(new(any)) != io.EOF || len(out.Picks) < 1 || len(out.Picks) > 3 {
		return nil, ErrSelection
	}
	seen := map[int]bool{}
	for i, x := range out.Picks {
		if x < 1 || x > n || seen[x] {
			return nil, ErrSelection
		}
		seen[x] = true
		out.Picks[i] = x - 1
	}
	return out.Picks, nil
}
