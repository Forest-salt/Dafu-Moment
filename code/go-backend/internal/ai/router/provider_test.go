package router

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProviderProtocols(t *testing.T) {
	for _, protocol := range []string{"openai", "anthropic"} {
		t.Run(protocol, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if protocol == "anthropic" {
					if r.URL.Path != "/messages" || r.Header.Get("x-api-key") != "fixture" {
						t.Error("bad anthropic request")
					}
					fmt.Fprint(w, `{"content":[{"type":"text","text":"你好"}]}`)
				} else {
					if r.URL.Path != "/chat/completions" || r.Header.Get("Authorization") != "Bearer fixture" {
						t.Error("bad openai request")
					}
					fmt.Fprint(w, `{"choices":[{"message":{"content":"你好"}}]}`)
				}
			}))
			defer srv.Close()
			cfg := Config{Protocol: protocol, APIKey: "fixture", BaseURL: srv.URL}
			got, err := Call(context.Background(), time.Second, cfg, []Message{{Role: "user", Content: "你好"}})
			if got != "你好" || err != nil {
				t.Fatal(got, err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err = Call(ctx, time.Second, cfg, nil); !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		})
	}
}

func TestProviderErrorPrivate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "private diagnostic", 429) }))
	defer srv.Close()
	_, err := Call(context.Background(), time.Second, Config{BaseURL: srv.URL}, nil)
	if err == nil || err.Error() != "LLM HTTP 429" {
		t.Fatal(err)
	}
}
