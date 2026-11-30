package winsys

// cdp.go pushes a stylesheet into a running Chromium-based desktop app
// (Electron or WebView2) over the Chrome DevTools Protocol. It only ever talks
// to loopback debug endpoints and never modifies the app's binaries or
// app.asar: the theme lives in a <style id="waifer-theme"> element that every
// Apply replaces in place.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// cdpStyleID is the id of the <style> element Waifer owns inside the app.
const cdpStyleID = "waifer-theme"

// Refused loopback connects can take ~2s on Windows, so stay above that.
const cdpTimeout = 3 * time.Second

type cdpTarget struct {
	Type                 string `json:"type"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

// injectCSSOverCDP upserts css into every page of the app listening on
// 127.0.0.1:port and returns how many pages were updated.
func injectCSSOverCDP(port int, css string) (int, error) {
	targets, err := listCDPTargets(port)
	if err != nil {
		return 0, err
	}
	script := cssInjectionScript(css)
	injected := 0
	var errs []error
	for _, target := range targets {
		if !isThemeableCDPTarget(target) {
			continue
		}
		if !isLoopbackDebuggerURL(target.WebSocketDebuggerURL, port) {
			errs = append(errs, fmt.Errorf("refusing non-loopback debugger URL %q", target.WebSocketDebuggerURL))
			continue
		}
		if err := cdpEvaluate(target.WebSocketDebuggerURL, script); err != nil {
			errs = append(errs, err)
			continue
		}
		injected++
	}
	if injected == 0 {
		if len(errs) > 0 {
			return 0, errors.Join(errs...)
		}
		return 0, fmt.Errorf("no themeable pages on 127.0.0.1:%d", port)
	}
	return injected, nil
}

func listCDPTargets(port int) ([]cdpTarget, error) {
	client := &http.Client{Timeout: cdpTimeout}
	resp, err := client.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/json/list")
	if err != nil {
		return nil, fmt.Errorf("no debug endpoint on 127.0.0.1:%d (run the desktop-app setup in Waifer's settings, then restart the app)", port)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("debug endpoint on 127.0.0.1:%d answered %s", port, resp.Status)
	}
	var targets []cdpTarget
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&targets); err != nil {
		return nil, fmt.Errorf("read debug target list: %w", err)
	}
	return targets, nil
}

// isThemeableCDPTarget keeps app pages and Electron webviews, skipping
// workers and DevTools itself.
func isThemeableCDPTarget(target cdpTarget) bool {
	if target.WebSocketDebuggerURL == "" || strings.HasPrefix(target.URL, "devtools://") {
		return false
	}
	return target.Type == "page" || target.Type == "webview"
}

// isLoopbackDebuggerURL guards against a debug endpoint that advertises a
// socket anywhere other than this machine's loopback on the expected port.
func isLoopbackDebuggerURL(raw string, port int) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "ws" || parsed.Port() != strconv.Itoa(port) {
		return false
	}
	host := parsed.Hostname()
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// cssInjectionScript builds an idempotent expression that creates or updates
// the Waifer <style> element and moves it last so it wins the cascade.
func cssInjectionScript(css string) string {
	encoded, _ := json.Marshal(css) // a string always marshals
	id, _ := json.Marshal(cdpStyleID)
	return `(() => {
  const css = ` + string(encoded) + `;
  let style = document.getElementById(` + string(id) + `);
  if (!style) {
    style = document.createElement("style");
    style.id = ` + string(id) + `;
  }
  if (style.textContent !== css) style.textContent = css;
  (document.head || document.documentElement).append(style);
  return true;
})()`
}

type cdpResponse struct {
	ID     int `json:"id"`
	Result struct {
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	} `json:"result"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// cdpEvaluate runs expression once in the target over its debugger socket.
func cdpEvaluate(debuggerURL, expression string) error {
	dialer := websocket.Dialer{HandshakeTimeout: cdpTimeout}
	conn, _, err := dialer.Dial(debuggerURL, nil)
	if err != nil {
		return fmt.Errorf("connect %s: %w", debuggerURL, err)
	}
	defer conn.Close()
	_ = conn.SetWriteDeadline(time.Now().Add(cdpTimeout))
	_ = conn.SetReadDeadline(time.Now().Add(cdpTimeout))

	request := map[string]any{
		"id":     1,
		"method": "Runtime.evaluate",
		"params": map[string]any{"expression": expression, "returnByValue": true},
	}
	if err := conn.WriteJSON(request); err != nil {
		return fmt.Errorf("send to %s: %w", debuggerURL, err)
	}
	for {
		var response cdpResponse
		if err := conn.ReadJSON(&response); err != nil {
			return fmt.Errorf("read from %s: %w", debuggerURL, err)
		}
		if response.ID != 1 {
			continue // an unrelated event
		}
		if response.Error != nil {
			return fmt.Errorf("evaluate in %s: %s", debuggerURL, response.Error.Message)
		}
		if response.Result.ExceptionDetails != nil {
			return fmt.Errorf("evaluate in %s: %s", debuggerURL, response.Result.ExceptionDetails.Text)
		}
		return nil
	}
}
