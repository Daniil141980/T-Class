package auth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func testProfile() Profile {
	return Profile{Browser: map[string]string{"user-agent": "test-browser", "sec-ch-ua-platform": "\"macOS\""}, EDU: map[string]string{"x-client-id": "client", "x-embedded": "myt"}, Features: map[string]bool{}}
}

func reply(r *http.Request, status int, body, location string) *http.Response {
	h := http.Header{"Content-Type": []string{"application/json"}}
	if location != "" {
		h.Set("Location", location)
	}
	return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body)), Request: r}
}

func fakeLogin(t *testing.T, mode string) (*Session, error, int) {
	t.Helper()
	client := newHTTPClient()
	state := ""
	submitted, signins := 0, 0
	client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("User-Agent") != "test-browser" {
			t.Error("browser headers missing")
		}
		switch r.URL.Path {
		case "/auth/connect/authorize":
			state = r.URL.Query().Get("state")
			if r.URL.Query().Get("client_id") != "Edu" || state == "" {
				t.Error("wrong OAuth client/state")
			}
			location := "/auth/spa/login?returnUrl=%2Fcontinue"
			if mode == "external-start" {
				location = "https://outside.example/login"
			}
			return reply(r, 302, "", location), nil
		case "/auth/spa/login":
			response := reply(r, 200, "{}", "")
			response.Header.Add("Set-Cookie", "XSRF-TOKEN=hello%2Bworld; Path=/; Secure")
			return response, nil
		case "/auth/api/login/get-state":
			if r.Header.Get("X-Xsrf-Token") != "hello+world" {
				t.Error("XSRF not URL-decoded")
			}
			return reply(r, 200, `{"currentStep":"LoginPassword","loginStateId":"fresh"}`, ""), nil
		case "/auth/api/login/request":
			submitted++
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["loginStateId"] != "fresh" || body["password"] != "password" {
				t.Error("invalid login body")
			}
			if mode == "mfa" {
				return reply(r, 200, `{"currentStep":"Totp"}`, ""), nil
			}
			if mode == "rejected" {
				return reply(r, 200, `{"currentStep":"LoginPassword","errorCode":"invalid"}`, ""), nil
			}
			return reply(r, 200, `{"currentStep":"Complete","redirectUrl":"/continue"}`, ""), nil
		case "/continue":
			callbackState := state
			if mode == "wrong-state" {
				callbackState = "wrong"
			}
			location := callback + "?code=one-time&state=" + url.QueryEscape(callbackState)
			if mode == "external-callback" {
				location = "https://outside.example/steal"
			}
			return reply(r, 302, "", location), nil
		case "/api/auth/signin/v8":
			signins++
			if r.Header.Get("Origin") != eduOrigin || r.Header.Get("X-Request-Id") == "" {
				t.Error("EDU headers missing")
			}
			response := reply(r, 200, `{"user":{"id":1}}`, "")
			response.Header.Set("X-Edu-Csrf-Token", "test-csrf")
			response.Header.Add("Set-Cookie", "token=test-token; Path=/; Secure; HttpOnly; Max-Age=600")
			response.Header.Add("Set-Cookie", "refresh_token=test-refresh; Path=/api/auth; Secure; HttpOnly")
			return response, nil
		default:
			t.Fatalf("unexpected request to host/path %s %s", r.URL.Host, r.URL.Path)
			return nil, nil
		}
	})
	result, err := login(context.Background(), client, testProfile(), "login", "password")
	if submitted > 1 {
		t.Error("password was retried")
	}
	return result, err, signins
}

func TestLoginAndSessionRoundTrip(t *testing.T) {
	s, err, count := fakeLogin(t, "")
	if err != nil || count != 1 {
		t.Fatalf("login failed: %v", err)
	}
	path := filepath.Join(t.TempDir(), "session.json")
	if err := PrivateJSON(path, s); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Fatal("session must have mode 0600")
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "password") {
		t.Fatal("password was persisted")
	}
	reloaded, err := ReadSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = reloaded.Client(); err != nil {
		t.Fatal(err)
	}
	if reloaded.Cookies[0].Expires.IsZero() {
		t.Fatal("Max-Age was not converted to absolute expiry")
	}
	h1, h2 := http.Header{}, http.Header{}
	reloaded.Profile.EDUHeaders(h1, reloaded.SessionID, reloaded.CSRF)
	reloaded.Profile.EDUHeaders(h2, reloaded.SessionID, reloaded.CSRF)
	if h1.Get("X-Request-Id") == h2.Get("X-Request-Id") {
		t.Fatal("request UUID reused")
	}
	if h1.Get("X-Session-Id") != h2.Get("X-Session-Id") {
		t.Fatal("session ID changed")
	}
	stamp, err := url.PathUnescape(h1.Get("X-Request-Data"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = time.Parse(time.RFC3339Nano, stamp); err != nil {
		t.Fatal("bad request date")
	}
	// Verify domain and path handling of the cookie jar independently.
	c := newHTTPClient()
	origin, _ := url.Parse(eduOrigin)
	c.Jar.SetCookies(origin, reloaded.Cookies)
	outside, _ := url.Parse("https://outside.example/")
	if len(c.Jar.Cookies(outside)) != 0 {
		t.Fatal("cookies escaped EDU domain")
	}
	comments, _ := url.Parse(eduOrigin + "/api/v3/comments")
	if len(c.Jar.Cookies(comments)) != 1 {
		t.Fatal("refresh cookie path ignored")
	}
}

func TestLoginStopsBeforeCodeExchange(t *testing.T) {
	for _, mode := range []string{"wrong-state", "external-start", "external-callback", "mfa", "rejected"} {
		t.Run(mode, func(t *testing.T) {
			_, err, signins := fakeLogin(t, mode)
			if err == nil || signins != 0 {
				t.Fatal("unsafe/failed login continued")
			}
			if strings.Contains(err.Error(), "one-time") || strings.Contains(err.Error(), "outside.example") {
				t.Fatal("sensitive URL leaked")
			}
		})
	}
}

func TestExpiredTokenAndForeignCookiesRejected(t *testing.T) {
	for _, domain := range []string{"edu.tbank.ru", "outside.example"} {
		s := Session{Profile: testProfile(), Cookies: []*http.Cookie{{Name: "token", Value: "secret", Domain: domain, Expires: time.Now().Add(-time.Minute)}}}
		if _, err := s.Client(); err == nil {
			t.Fatal("expired/foreign cookie accepted")
		}
	}
}

func TestHARImportExcludesSecrets(t *testing.T) {
	raw := `{"log":{"entries":[{"request":{"url":"https://edu.tbank.ru/api/auth/refresh/v6","headers":[{"name":"user-agent","value":"browser"},{"name":"x-client-id","value":"client"},{"name":"Cookie","value":"SECRET"},{"name":"Authorization","value":"SECRET"},{"name":"x-edu-csrf-token","value":"SECRET"},{"name":"x-session-id","value":"SECRET"}],"postData":{"text":"{\"features\":{},\"password\":\"SECRET\"}"}}}]}}`
	path := filepath.Join(t.TempDir(), "capture.har")
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := ImportHAR(path)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(p)
	if strings.Contains(string(out), "SECRET") {
		t.Fatal("secret imported into client profile")
	}
}
