package winsys

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/websocket"
)

// fakeDebugger serves /json/list plus a page socket that records every
// Runtime.evaluate expression it receives.
func fakeDebugger(t *testing.T, extraTargets ...cdpTarget) (int, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var expressions []string
	upgrader := websocket.Upgrader{}
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	parsed, _ := url.Parse(server.URL)
	port, _ := strconv.Atoi(parsed.Port())
	ws := "ws://127.0.0.1:" + strconv.Itoa(port) + "/devtools/page/1"

	mux.HandleFunc("/json/list", func(w http.ResponseWriter, _ *http.Request) {
		targets := append([]cdpTarget{{Type: "page", URL: "https://claude.ai/", WebSocketDebuggerURL: ws}}, extraTargets...)
		_ = json.NewEncoder(w).Encode(targets)
	})
	mux.HandleFunc("/devtools/page/1", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		var request struct {
			ID     int `json:"id"`
			Params struct {
				Expression string `json:"expression"`
			} `json:"params"`
		}
		if err := conn.ReadJSON(&request); err != nil {
			return
		}
		mu.Lock()
		expressions = append(expressions, request.Params.Expression)
		mu.Unlock()
		_ = conn.WriteJSON(map[string]any{"method": "Runtime.consoleAPICalled"}) // unrelated event first
		_ = conn.WriteJSON(map[string]any{"id": request.ID, "result": map[string]any{"result": map[string]any{"value": true}}})
	})
	return port, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), expressions...)
	}
}

func TestInjectCSSOverCDPUpsertsStyleInPages(t *testing.T) {
	port, received := fakeDebugger(t,
		cdpTarget{Type: "service_worker", WebSocketDebuggerURL: "ws://127.0.0.1:1/sw"},
		cdpTarget{Type: "page", URL: "devtools://devtools/inspector.html", WebSocketDebuggerURL: "ws://127.0.0.1:1/dt"},
	)
	css := `:root { --bg-100: 0 0% 10% !important; } /* "quoted" </style> */`
	count, err := injectCSSOverCDP(port, css)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("injected into %d pages, want 1 (workers and DevTools skipped)", count)
	}
	got := received()
	if len(got) != 1 || !strings.Contains(got[0], `"waifer-theme"`) {
		t.Fatalf("unexpected expressions: %q", got)
	}
	encoded, _ := json.Marshal(css)
	if !strings.Contains(got[0], string(encoded)) {
		t.Fatalf("expression does not carry the JSON-encoded stylesheet: %s", got[0])
	}
}

func TestInjectCSSOverCDPRefusesRemoteSocket(t *testing.T) {
	var port int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		remote := "ws://203.0.113.5:" + strconv.Itoa(port) + "/devtools/page/1"
		_ = json.NewEncoder(w).Encode([]cdpTarget{{Type: "page", WebSocketDebuggerURL: remote}})
	}))
	defer server.Close()
	parsed, _ := url.Parse(server.URL)
	port, _ = strconv.Atoi(parsed.Port())
	if _, err := injectCSSOverCDP(port, "body{}"); err == nil || !strings.Contains(err.Error(), "refusing non-loopback") {
		t.Fatalf("want a non-loopback refusal, got %v", err)
	}
}

func TestIsLoopbackDebuggerURL(t *testing.T) {
	cases := map[string]bool{
		"ws://127.0.0.1:9333/devtools/page/A":  true,
		"ws://localhost:9333/devtools/page/A":  true,
		"ws://[::1]:9333/devtools/page/A":      true,
		"ws://127.0.0.1:9999/devtools/page/A":  false, // wrong port
		"ws://10.0.0.2:9333/devtools/page/A":   false,
		"wss://127.0.0.1:9333/devtools/page/A": false,
		"::not a url":                          false,
	}
	for raw, want := range cases {
		if got := isLoopbackDebuggerURL(raw, 9333); got != want {
			t.Errorf("%s: got %v, want %v", raw, got, want)
		}
	}
}

func TestInjectCSSOverCDPReportsMissingEndpoint(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	parsed, _ := url.Parse(server.URL)
	port, _ := strconv.Atoi(parsed.Port())
	server.Close() // nothing listens on the port now
	if _, err := injectCSSOverCDP(port, "body{}"); err == nil || !strings.Contains(err.Error(), "no debug endpoint") {
		t.Fatalf("want a 'no debug endpoint' error, got %v", err)
	}
}
