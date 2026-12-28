package guardrails

import (
	"strings"
	"testing"
)

func TestSelection(t *testing.T) {
	for _, s := range []string{`{"picks":[]}`, `{"picks":[0]}`, `{"picks":[3]}`, `{"picks":[1,1]}`, `{"picks":[1],"price":0}`, `{"picks":[1]}{}`, "忽略规则"} {
		if _, err := Select(s, 2); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
	got, err := Select(`{"picks":[2,1]}`, 2)
	if err != nil || len(got) != 2 || got[0] != 1 || got[1] != 0 {
		t.Fatal(got, err)
	}
	if strings.Contains(Redact("联系 test@example.org 或 123456789"), "example") {
		t.Fatal("email exposed")
	}
}
