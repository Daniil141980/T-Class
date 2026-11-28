package auth

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/net/publicsuffix"
	"local/edu-auth/internal/api"
)

const authOrigin = "https://twork.tbank.ru"
const eduOrigin = "https://edu.tbank.ru"
const callback = eduOrigin + "/sign-in/callback/wo"

type Session struct {
	CreatedAt time.Time      `json:"created_at"`
	Profile   Profile        `json:"profile"`
	SessionID string         `json:"session_id"`
	CSRF      string         `json:"csrf"`
	Cookies   []*http.Cookie `json:"cookies"`
}

func newHTTPClient() *http.Client {
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &http.Client{Jar: jar, Timeout: 30 * time.Second, Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func resolve(base *url.URL, location string) (*url.URL, error) {
	if location == "" {
		return nil, errors.New("missing redirect Location")
	}
	u, err := url.Parse(location)
	if err != nil {
		return nil, errors.New("invalid redirect URL")
	}
	u = base.ResolveReference(u)
	if u.Scheme != "https" || u.User != nil || u.Fragment != "" {
		return nil, errors.New("unsafe redirect URL")
	}
	return u, nil
}

func safeStatus(operation string, status int) error {
	return fmt.Errorf("%s: HTTP %d; stopped", operation, status)
}

func authEditor(p Profile, client *http.Client, referer string) api.RequestEditorFn {
	return func(_ context.Context, r *http.Request) error {
		if r.URL.Scheme != "https" || r.URL.Host != "twork.tbank.ru" {
			return errors.New("unexpected auth origin")
		}
		p.BrowserHeaders(r.Header)
		r.Header.Set("Origin", authOrigin)
		r.Header.Set("Referer", referer)
		r.Header.Set("Accept", "application/json")
		r.Header.Set("X-Requested-With", "XMLHttpRequest")
		r.Header.Set("Sec-Fetch-Dest", "empty")
		r.Header.Set("Sec-Fetch-Mode", "cors")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		for _, c := range client.Jar.Cookies(r.URL) {
			if strings.EqualFold(c.Name, "XSRF-TOKEN") {
				v, err := url.PathUnescape(c.Value)
				if err != nil {
					return errors.New("invalid XSRF cookie")
				}
				r.Header.Set("X-XSRF-TOKEN", v)
			}
		}
		return nil
	}
}

func eduEditor(p Profile, id, csrf string) api.RequestEditorFn {
	return func(_ context.Context, r *http.Request) error {
		if r.URL.Scheme != "https" || r.URL.Host != "edu.tbank.ru" {
			return errors.New("unexpected EDU origin")
		}
		p.EDUHeaders(r.Header, id, csrf)
		return nil
	}
}

func getPage(ctx context.Context, client *http.Client, p Profile, u *url.URL) (*http.Response, error) {
	if u.Scheme != "https" || u.Host != "twork.tbank.ru" || u.User != nil {
		return nil, errors.New("unexpected redirect host")
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, errors.New("cannot construct page request")
	}
	p.BrowserHeaders(r.Header)
	response, err := client.Do(r)
	if err != nil {
		return nil, errors.New("page network/TLS request failed")
	}
	// Discard a bounded body to permit connection reuse without logging HTML.
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 2<<20))
	response.Body.Close()
	return response, nil
}

func Login(ctx context.Context, p Profile, username, password string) (*Session, error) {
	return login(ctx, newHTTPClient(), p, username, password)
}

func login(ctx context.Context, client *http.Client, p Profile, username, password string) (*Session, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if username == "" || password == "" {
		return nil, errors.New("login and password are required")
	}
	state, id := rand.Text(), uuid.NewString()
	portal, err := api.NewClientWithResponses(authOrigin, api.WithHTTPClient(client))
	if err != nil {
		return nil, errors.New("cannot create OAuth client")
	}
	start, err := portal.AuthorizeWithResponse(ctx, &api.AuthorizeParams{
		ClientId: "Edu", ResponseType: "code", ResponseMode: "query", Scope: "openid profile", RedirectUri: callback, State: state,
	}, func(_ context.Context, r *http.Request) error { p.BrowserHeaders(r.Header); return nil })
	if err != nil {
		return nil, errors.New("authorize network or response error")
	}
	if start.StatusCode() != 302 {
		return nil, safeStatus("authorize", start.StatusCode())
	}
	loginURL, err := resolve(start.HTTPResponse.Request.URL, start.HTTPResponse.Header.Get("Location"))
	if err != nil {
		return nil, err
	}
	if loginURL.Host != "twork.tbank.ru" || loginURL.Path != "/auth/spa/login" {
		return nil, errors.New("unexpected login redirect")
	}
	returnURLs := loginURL.Query()["returnUrl"]
	if len(returnURLs) != 1 || returnURLs[0] == "" {
		return nil, errors.New("missing or ambiguous returnUrl")
	}
	page, err := getPage(ctx, client, p, loginURL)
	if err != nil {
		return nil, err
	}
	if page.StatusCode != 200 {
		return nil, safeStatus("login page", page.StatusCode)
	}
	editor := authEditor(p, client, loginURL.String())
	current, err := portal.GetLoginStateWithResponse(ctx, api.LoginContext{ReturnUrl: returnURLs[0], SecondFactorOverFidoPriority: true}, editor)
	if err != nil {
		return nil, errors.New("get-state network or response error")
	}
	if current.StatusCode() != 200 || current.JSON200 == nil {
		return nil, safeStatus("get-state", current.StatusCode())
	}
	st := current.JSON200
	if st.CurrentStep != "LoginPassword" || st.LoginStateId == nil || *st.LoginStateId == "" {
		return nil, errors.New("interactive login step required; no password submitted")
	}
	submitted, err := portal.SubmitPasswordWithResponse(ctx, api.PasswordRequest{
		Login: username, Password: &password, Action: "EnterPassword", CurrentStep: "LoginPassword", LoginStateId: *st.LoginStateId,
		ReturnUrl: returnURLs[0], SecondFactorOverFidoPriority: true, VisitorId: p.Visitor.ID, VisitorIdGenerationDuration: p.Visitor.Duration,
	}, editor)
	if err != nil {
		return nil, errors.New("password request network or response error; not retried")
	}
	if submitted.StatusCode() != 200 || submitted.JSON200 == nil {
		return nil, safeStatus("password", submitted.StatusCode())
	}
	st = submitted.JSON200
	if st.ErrorCode != nil || (st.HasValidationFailed != nil && *st.HasValidationFailed) {
		return nil, errors.New("login rejected; not retried")
	}
	if st.CurrentStep != "Complete" || st.RedirectUrl == nil {
		return nil, errors.New("MFA or interactive step required; stopped")
	}
	base, _ := url.Parse(authOrigin)
	next, err := resolve(base, *st.RedirectUrl)
	if err != nil {
		return nil, err
	}
	code := ""
	for range 10 {
		if next.Host == "edu.tbank.ru" && next.Path == "/sign-in/callback/wo" {
			values := next.Query()
			if len(values["state"]) != 1 || values.Get("state") != state {
				return nil, errors.New("OAuth state mismatch")
			}
			if len(values["code"]) == 1 {
				code = values.Get("code")
			}
			break
		}
		r, err := getPage(ctx, client, p, next)
		if err != nil {
			return nil, err
		}
		if r.StatusCode != 302 && r.StatusCode != 303 {
			return nil, safeStatus("OAuth callback", r.StatusCode)
		}
		next, err = resolve(next, r.Header.Get("Location"))
		if err != nil {
			return nil, err
		}
	}
	if code == "" {
		return nil, errors.New("missing one-time OAuth code")
	}
	edu, err := api.NewClientWithResponses(eduOrigin, api.WithHTTPClient(client))
	if err != nil {
		return nil, errors.New("cannot create EDU client")
	}
	features := p.Features
	if features == nil {
		features = map[string]bool{}
	}
	signed, err := edu.SignInWithResponse(ctx, api.SignInJSONRequestBody{WoCode: code, Features: features, Data: map[string]interface{}{}}, eduEditor(p, id, ""))
	if err != nil {
		return nil, errors.New("EDU signin network or response error")
	}
	if signed.StatusCode() != 200 || signed.JSON200 == nil {
		return nil, safeStatus("EDU signin", signed.StatusCode())
	}
	result := &Session{CreatedAt: time.Now().UTC(), Profile: p, SessionID: id, CSRF: signed.HTTPResponse.Header.Get("X-Edu-Csrf-Token")}
	hasToken := false
	for _, c := range signed.HTTPResponse.Cookies() {
		if c.Domain == "" {
			c.Domain = "edu.tbank.ru"
		}
		if strings.TrimPrefix(c.Domain, ".") != "edu.tbank.ru" {
			continue
		}
		if c.Path == "" {
			c.Path = "/"
		}
		// Persist an absolute expiry even when the server sends only Max-Age.
		if c.MaxAge > 0 && c.Expires.IsZero() {
			c.Expires = time.Now().Add(time.Duration(c.MaxAge) * time.Second)
		}
		if c.MaxAge < 0 || (!c.Expires.IsZero() && !c.Expires.After(time.Now())) {
			continue
		}
		result.Cookies = append(result.Cookies, c)
		if c.Name == "token" && c.Value != "" {
			hasToken = true
		}
	}
	if !hasToken || result.CSRF == "" || len(signed.JSON200.User) == 0 {
		return nil, errors.New("EDU did not return a complete authenticated session")
	}
	return result, nil
}

func ReadSession(path string) (*Session, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("cannot read session")
	}
	var s Session
	if json.Unmarshal(raw, &s) != nil {
		return nil, errors.New("invalid session JSON")
	}
	if err := s.Profile.Validate(); err != nil {
		return nil, err
	}
	if s.CSRF == "" || s.SessionID == "" {
		return nil, errors.New("incomplete session")
	}
	return &s, nil
}

func (s *Session) Client() (*api.ClientWithResponses, error) {
	client := newHTTPClient()
	origin, _ := url.Parse(eduOrigin)
	hasToken := false
	for _, cookie := range s.Cookies {
		if cookie == nil || strings.TrimPrefix(cookie.Domain, ".") != "edu.tbank.ru" {
			return nil, errors.New("unexpected cookie domain")
		}
		c := *cookie
		// Do not restart Max-Age on every reload.
		c.MaxAge = 0
		if !c.Expires.IsZero() && !c.Expires.After(time.Now()) {
			continue
		}
		if c.Name == "token" && c.Value != "" {
			hasToken = true
		}
		client.Jar.SetCookies(origin, []*http.Cookie{&c})
	}
	if !hasToken {
		return nil, errors.New("EDU token missing or expired; sign in again")
	}
	return api.NewClientWithResponses(eduOrigin, api.WithHTTPClient(client), api.WithRequestEditorFn(eduEditor(s.Profile, s.SessionID, s.CSRF)))
}
