package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsent(t *testing.T) {
	for _, category := range []string{"Public Domain", "My copyright", "Resell Copyright", "unknown", "", "My copyright"} {
		vals := url.Values{"rights": {category}, "locale": {"en"}, "confirm": {"yes"}}
		good := category != "" && category != "unknown"
		claim, err := declare("account-test", &http.Request{PostForm: vals})
		if (err == nil) != good || good && (!claim.Confirmed || claim.Account != "test" || claim.Language != "en" || claim.Statement != localized["en"].words["pledge"] || claim.AcceptedAt.IsZero()) {
			t.Fatal(category, err)
		}
		vals.Add("rights", "My copyright")
		if _, e := declare("account-test", &http.Request{PostForm: vals}); e == nil {
			t.Fatal("multiple claims")
		}
		vals.Del("confirm")
		vals.Set("rights", "Public Domain")
		if _, e := declare("account-test", &http.Request{PostForm: vals}); e == nil {
			t.Fatal("no pledge")
		}
	}
}
func TestPrivacy(t *testing.T) {
	for _, fields := range []url.Values{{"private": {"1"}, "billing": {"paid"}, "price": {"1"}}, {"private": {"1"}, "price": {"1"}}, {"private": {"1", "0"}}} {
		if _, e := price(&http.Request{PostForm: fields}); e == nil {
			t.Fatal(fields)
		}
	}
	if n, e := price(&http.Request{PostForm: url.Values{"private": {"1"}}}); n != 0 || e != nil {
		t.Fatal(n, e)
	}
	c := catalog{}
	a := Asset{ID: unique(), Private: true, SHA256: "digest"}
	c.put("account-a", a)
	if c.check(a.key("account-a"), "", 0) == nil || c.check(a.key("account-b"), "", 0) != nil || c.check("digest", "", 100) != nil {
		t.Fatal("private scope")
	}
}
func TestLocalePages(t *testing.T) {
	s := studio{root: t.TempDir(), origin: "http://127.0.0.1:8787"}
	dir := filepath.Join(s.root, "account-local")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := save(dir, []Server{{ID: unique(), Name: "Tên máy chủ", Assets: []Asset{{Private: true, ID: unique(), Name: "abc"}}}}); err != nil {
		t.Fatal(err)
	}
	for _, lang := range languages {
		for _, tab := range []string{"assets", "fees", "servers"} {
			r := httptest.NewRequest("GET", s.origin+"/?tab="+tab+"&lang="+lang.Code, nil)
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			b := w.Body.String()
			if w.Code != 200 || !strings.Contains(b, "</html>") || !strings.Contains(b, `lang="`+lang.Code+`"`) || !strings.Contains(b, "Tên máy chủ") && tab != "fees" {
				t.Fatal(tab, lang.Code, b[len(b)/2:])
			}
			if tab == "assets" && (!strings.Contains(b, localized[lang.Code].words["pledge"]) || strings.Count(b, `name="rights"`) != 3 || !strings.Contains(b, `class="prices" disabled`)) {
				t.Fatal("asset form", lang.Code)
			}
		}
	}
}
func TestNativeLoopback(t *testing.T) {
	exe := os.Getenv("NEO_TEST_EXE")
	if exe == "" {
		t.Skip("set NEO_TEST_EXE to the loopback-only test build")
	}
	receiver := studio{root: t.TempDir(), key: strings.Repeat("z", 32), origin: "https://example.test"}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer integration-test" {
			http.Error(w, "unauthorized", 401)
			return
		}
		r.Header.Set("X-Neo-Account", "creator")
		r.Header.Set("X-Neo-Key", receiver.key)
		receiver.ServeHTTP(w, r)
	}))
	defer proxy.Close()
	hashExe := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		return hex.EncodeToString(sum[:])
	}
	tr := transport{exe, proxy.URL, "integration-test", hashExe(exe)}
	if verifyUploader(exe, "wrong") == nil {
		t.Fatal("unexpected binary")
	}
	dir := t.TempDir()
	data := []byte("{}")
	hash := sha256.Sum256(data)
	a := Asset{ID: unique(), Name: "asset.json", Ext: ".json", Size: 2, SHA256: hex.EncodeToString(hash[:]), Private: true, Declaration: &Declaration{Confirmed: true, Account: "other", Language: "vi", Statement: localized["vi"].words["pledge"], Category: "Public Domain"}}
	s := Server{ID: unique(), Name: "Neo", Capacity: 200, Chunk: 4096, Log: "info", Assets: []Asset{a}}
	if err := os.WriteFile(filepath.Join(dir, a.ID+".blob"), data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := tr.send(ctx, dir, s, ""); err != nil {
		t.Fatal(err)
	}
	if err := tr.send(ctx, dir, s, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := tr.send(ctx, dir, s, a.ID); err != nil {
		t.Fatal("retry", err)
	}
	rows, err := load(filepath.Join(receiver.root, "account-creator"))
	if err != nil || len(rows) != 1 || len(rows[0].Assets) != 1 || rows[0].Assets[0].Declaration.Account != "creator" || !rows[0].Assets[0].Private {
		t.Fatal(rows, err)
	}
	s.Assets[0].Price = 100
	if err := tr.send(ctx, dir, s, a.ID); err == nil {
		t.Fatal("paid private")
	}
	tr.token = "wrong"
	if err := tr.send(ctx, dir, s, ""); err == nil {
		t.Fatal("unauthorized")
	}
	tr.token = "integration-test"
	tr.exe = filepath.Join(filepath.Dir(exe), "neo-upload.exe")
	tr.digest = hashExe(tr.exe)
	if err := tr.send(ctx, dir, s, ""); err == nil {
		t.Fatal("plaintext allowed")
	}
}
