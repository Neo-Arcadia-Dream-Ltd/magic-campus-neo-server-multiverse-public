package main

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestIndex(t *testing.T) {
	s := studio{root: t.TempDir(), origin: "https://studio.example", key: strings.Repeat("x", 32)}
	for _, user := range []string{"alice", "bob"} {
		dir := filepath.Join(s.root, "account-"+user)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		server := Server{ID: user}
		if user == "alice" {
			a := Asset{ID: unique(), Name: "original.json", Ext: ".json", Size: 2, Price: 500}
			if err := os.WriteFile(filepath.Join(dir, a.ID+".blob"), []byte("{}"), 0600); err != nil {
				t.Fatal(err)
			}
			server.Assets = []Asset{a}
		}
		if err := save(dir, []Server{server}); err != nil {
			t.Fatal(err)
		}
	}
	report, err := s.scan()
	if err != nil || report.Updated != 1 || report.Contents != 1 {
		t.Fatal(report, err)
	}
	send := func(amount, body string) int {
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		w.WriteField("id", "bob")
		if amount == "free" {
			w.WriteField("billing", "free")
		} else {
			w.WriteField("billing", "paid")
		}
		w.WriteField("price", amount)
		w.WriteField("rights", "My copyright")
		w.WriteField("locale", "vi")
		w.WriteField("confirm", "yes")
		f, _ := w.CreateFormFile("file", "renamed.json")
		f.Write([]byte(body))
		w.Close()
		r := httptest.NewRequest("POST", "/upload", &b)
		r.Header.Set("Content-Type", w.FormDataContentType())
		r.Header.Set("X-Neo-Account", "bob")
		r.Header.Set("X-Neo-Key", s.key)
		r.Header.Set("Origin", s.origin)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, r)
		return rec.Code
	}
	for _, tc := range []struct {
		amount string
		want   int
	}{{"6", 409}, {"5", 409}, {"4", 303}, {"4.5", 409}, {"0.19", 400}, {"0.20", 303}} {
		if got := send(tc.amount, "{}"); got != tc.want {
			t.Fatalf("price %s: %d", tc.amount, got)
		}
	}
	dir := filepath.Join(s.root, "account-bob")
	servers, _ := load(dir)
	last := servers[0].Assets[1]
	form := url.Values{"id": {"bob"}, "file": {last.ID}, "price": {"4"}, "billing": {"paid"}}
	r := httptest.NewRequest("POST", "/price", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if _, err := s.index.change(dir, r, servers, &servers[0]); err != errDuplicate {
		t.Fatal(err)
	}
	if send("free", "{}") != 303 || send("free", "{}") != 409 || send("1", "{}") != 409 {
		t.Fatal("free floor")
	}
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := range codes {
		wg.Go(func() { codes[i] = send("1", "[]") })
	}
	wg.Wait()
	slices.Sort(codes)
	if !slices.Equal(codes, []int{303, 409}) {
		t.Fatal(codes)
	}
	report, err = s.scan()
	if err != nil || report.Updated != 0 || report.Assets != 5 || report.Contents != 2 || report.Duplicates != 3 {
		t.Fatal(report, err)
	}
	blobs, _ := filepath.Glob(filepath.Join(dir, "*.blob"))
	if len(blobs) != 4 {
		t.Fatal(blobs)
	}
	if err := os.WriteFile(filepath.Join(dir, last.ID+".blob"), []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.scan(); err == nil || s.index != nil {
		t.Fatal("unexpected blob accepted")
	}
	if send("1", "true") != 503 {
		t.Fatal("incomplete index allowed upload")
	}
}
