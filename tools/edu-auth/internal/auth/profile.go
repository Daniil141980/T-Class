package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	Browser  map[string]string `json:"browser"`
	EDU      map[string]string `json:"edu"`
	Features map[string]bool   `json:"features"`
	Visitor  struct {
		ID       *string  `json:"visitorId,omitempty"`
		Duration *float32 `json:"visitorIdGenerationDuration,omitempty"`
	} `json:"visitor"`
}

var browserKeys = keySet("user-agent accept-language sec-ch-ua sec-ch-ua-mobile sec-ch-ua-platform sec-ch-ua-platform-version sec-ch-ua-full-version-list sec-ch-ua-arch sec-ch-ua-bitness priority")
var eduKeys = keySet("accept referer x-client-id x-edu-host x-embedded x-app-version")

func keySet(s string) map[string]bool {
	result := map[string]bool{}
	for _, k := range strings.Fields(s) {
		result[k] = true
	}
	return result
}

func ImportHAR(path string) (Profile, error) {
	var har struct {
		Log struct {
			Entries []struct {
				Request struct {
					URL      string                         `json:"url"`
					Headers  []struct{ Name, Value string } `json:"headers"`
					PostData struct{ Text string }          `json:"postData"`
				} `json:"request"`
			} `json:"entries"`
		} `json:"log"`
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, errors.New("cannot read HAR")
	}
	if json.Unmarshal(raw, &har) != nil {
		return Profile{}, errors.New("invalid HAR")
	}
	p := Profile{Browser: map[string]string{}, EDU: map[string]string{}, Features: map[string]bool{}}
	for _, e := range har.Log.Entries {
		u, err := url.Parse(e.Request.URL)
		if err != nil || u.Scheme != "https" || (u.Host != "twork.tbank.ru" && u.Host != "edu.tbank.ru") {
			continue
		}
		for _, h := range e.Request.Headers {
			k := strings.ToLower(h.Name)
			if browserKeys[k] {
				p.Browser[k] = h.Value
			}
			if u.Host == "edu.tbank.ru" && eduKeys[k] {
				p.EDU[k] = h.Value
			}
		}
		if u.Host == "edu.tbank.ru" && u.Path == "/api/auth/refresh/v6" {
			var body struct {
				Features map[string]bool `json:"features"`
			}
			if json.Unmarshal([]byte(e.Request.PostData.Text), &body) == nil && body.Features != nil {
				p.Features = body.Features
			}
		}
		if u.Host == "twork.tbank.ru" && u.Path == "/auth/api/login/request" {
			_ = json.Unmarshal([]byte(e.Request.PostData.Text), &p.Visitor)
		}
	}
	if err := p.Validate(); err != nil {
		return Profile{}, err
	}
	return p, nil
}

func (p Profile) Validate() error {
	if p.Browser["user-agent"] == "" || p.EDU["x-client-id"] == "" {
		return errors.New("profile requires User-Agent and EDU x-client-id")
	}
	for k := range p.Browser {
		if !browserKeys[k] {
			return errors.New("unexpected browser header in profile")
		}
	}
	for k := range p.EDU {
		if !eduKeys[k] {
			return errors.New("unexpected EDU header in profile")
		}
	}
	return nil
}

func ReadProfile(path string) (Profile, error) {
	var p Profile
	raw, err := os.ReadFile(path)
	if err != nil {
		return p, errors.New("cannot read client profile")
	}
	if json.Unmarshal(raw, &p) != nil {
		return p, errors.New("invalid client profile")
	}
	return p, p.Validate()
}

func PrivateJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return errors.New("cannot create output directory")
	}
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return errors.New("cannot encode output")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".edu-auth-*")
	if err != nil {
		return errors.New("cannot create private output")
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(append(raw, '\n')); err != nil {
		f.Close()
		return errors.New("cannot write output")
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return errors.New("cannot sync output")
	}
	if err = f.Close(); err != nil {
		return errors.New("cannot close output")
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return errors.New("cannot replace output")
	}
	return nil
}

func (p Profile) BrowserHeaders(h http.Header) {
	for k, v := range p.Browser {
		h.Set(k, v)
	}
}

func (p Profile) EDUHeaders(h http.Header, sessionID, csrf string) {
	p.BrowserHeaders(h)
	for k, v := range p.EDU {
		h.Set(k, v)
	}
	h.Set("Origin", eduOrigin)
	h.Set("X-Edu-Host", "edu.tbank.ru")
	if h.Get("Referer") == "" {
		h.Set("Referer", eduOrigin+"/?target=myt")
	}
	if h.Get("Accept") == "" {
		h.Set("Accept", "application/json, text/plain, */*")
	}
	h.Set("X-Session-Id", sessionID)
	h.Set("X-Request-Id", uuid.NewString())
	stamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	h.Set("X-Request-Data", strings.ReplaceAll(url.QueryEscape(stamp), "+", "%20"))
	h.Set("Sec-Fetch-Dest", "empty")
	h.Set("Sec-Fetch-Mode", "cors")
	h.Set("Sec-Fetch-Site", "same-origin")
	if csrf != "" {
		h.Set("X-Edu-Csrf-Token", csrf)
	}
}
