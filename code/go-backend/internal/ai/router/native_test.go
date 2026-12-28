package router

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNativeSelection(t *testing.T) {
	for _, protocol := range []string{"openai", "anthropic", "legacy"} {
		t.Run(protocol, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				if protocol == "legacy" && body["tools"] != nil {
					w.WriteHeader(422)
					return
				}
				if protocol != "legacy" && body["tools"] == nil {
					t.Error("missing tool schema")
				}
				switch protocol {
				case "anthropic":
					fmt.Fprint(w, `{"content":[{"type":"tool_use","name":"select_candidates","input":{"picks":[2]}}]}`)
				case "openai":
					fmt.Fprint(w, `{"choices":[{"message":{"tool_calls":[{"function":{"name":"select_candidates","arguments":"{\"picks\":[2]}"}}]}}]}`)
				default:
					fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"picks\":[2]}"}}]}`)
				}
			}))
			defer server.Close()
			got, err := Call(context.Background(), time.Second, Config{BaseURL: server.URL, Protocol: protocol}, []Message{{Role: "system", Content: "[rank-v2]test"}})
			if err != nil || got != `{"picks":[2]}` {
				t.Fatal(got, err)
			}
		})
	}
}
