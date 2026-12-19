package router

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestFallbackAndCircuit(t *testing.T) {
	var count atomic.Int32
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { count.Add(1); w.WriteHeader(503) }))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}]}`)
	}))
	defer good.Close()
	var chain Chain
	list := []Target{{"first", Config{BaseURL: bad.URL}}, {"second", Config{BaseURL: good.URL}}}
	for i := 0; i < 3; i++ {
		v, e := chain.Run(context.Background(), list, nil, time.Second)
		if e != nil || v != "ok" {
			t.Fatal(v, e)
		}
	}
	if count.Load() != 3 || chain.allow("first") || !chain.allow("second") {
		t.Fatal("circuit failed", count.Load())
	}
}
