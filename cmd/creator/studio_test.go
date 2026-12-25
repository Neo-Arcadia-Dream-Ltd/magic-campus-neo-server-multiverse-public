package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnnual(t *testing.T) {
	for _, tc := range []struct{ gross, fee int64 }{{0, 0}, {49, 0}, {50, 1}, {100000, 1000}, {100100, 1010}, {200000, 11000}, {250000, 15000}, {300000, 19000}, {400000, 24000}, {100000000, 5004000}} {
		r := settle(tc.gross)
		if r.Fee != tc.fee || r.Net+r.Fee != tc.gross {
			t.Fatal(r)
		}
	}
	for _, s := range []string{"-1", "1e1", "0.001", "NaN", "1,000.00"} {
		if _, e := cents(s); e == nil {
			t.Fatal(s)
		}
	}
}
func TestStudio(t *testing.T) {
	s := studio{root: t.TempDir(), origin: "https://studio.example", key: strings.Repeat("a", 32)}
	run := func(account string, r *http.Request, code int) string {
		t.Helper()
		r.Header.Set("X-Neo-Account", account)
		r.Header.Set("X-Neo-Key", s.key)
		r.Header.Set("Origin", s.origin)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%d: %s", w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	get := func(account, path string, code int) string {
		return run(account, httptest.NewRequest("GET", path, nil), code)
	}
	post := func(path string, v url.Values, code int) {
		r := httptest.NewRequest("POST", path, strings.NewReader(v.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		run("alice", r, code)
	}
	for _, n := range []string{"A", "B"} {
		post("/create", url.Values{"name": {n}, "capacity": {"250"}, "chunk": {"4096"}, "level": {"info"}}, 303)
	}
	dir := filepath.Join(s.root, "account-alice")
	servers, e := load(dir)
	if e != nil || len(servers) != 2 {
		t.Fatal(servers, e)
	}
	id := servers[0].ID
	if !strings.Contains(get("alice", "/config?id="+id, 200), "MCGAME_RTMP_MAX_CONNECTIONS=250") {
		t.Fatal("config")
	}
	get("bob", "/config?id="+id, 404)
	get("", "/", 401)
	uploadFile := func(amount, body string, code int) {
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		w.WriteField("id", id)
		w.WriteField("billing", "paid")
		w.WriteField("price", amount)
		w.WriteField("rights", "My copyright")
		w.WriteField("locale", "vi")
		w.WriteField("confirm", "yes")
		f, _ := w.CreateFormFile("file", "data.json")
		f.Write([]byte(body))
		w.Close()
		r := httptest.NewRequest("POST", "/upload", &b)
		r.Header.Set("Content-Type", w.FormDataContentType())
		run("alice", r, code)
	}
	uploadFile("20.01", "{}", 400)
	uploadFile("0.19", "{}", 400)
	uploadFile("0", "{}", 400)
	uploadFile("10", "invalid", 400)
	uploadFile("20,00", "{}", 303)
	uploadFile("20", "{}", 409)
	servers, _ = load(dir)
	if len(servers[0].Assets) != 1 || servers[0].Assets[0].Price != 2000 {
		t.Fatal(servers)
	}
	asset := servers[0].Assets[0].ID
	path := "/asset?id=" + id + "&file=" + asset
	if get("alice", path, 200) != "{}" {
		t.Fatal("blob")
	}
	get("bob", path, 404)
	if !strings.Contains(get("alice", "/?tab=assets&id="+id, 200), "20.00") {
		t.Fatal("asset page")
	}
	post("/price", url.Values{"id": {id}, "file": {asset}, "billing": {"paid"}, "price": {"0.19"}}, 400)
	post("/price", url.Values{"id": {id}, "file": {asset}, "billing": {"paid"}, "price": {"0.20"}}, 303)
	uploadFile("0.20", "{}", 409)
	post("/price", url.Values{"id": {id}, "file": {asset}, "billing": {"free"}}, 303)
	servers, _ = load(dir)
	if servers[0].Assets[0].Price != 0 {
		t.Fatal("free")
	}
	rows := []payment{{"a", id, 2025, 100000}, {"b", servers[1].ID, 2025, 210000}, {"c", id, 2025, -10000}, {"d", id, 2024, 8000}}
	data, _ := json.Marshal(rows)
	os.WriteFile(filepath.Join(dir, "payments.json"), data, 0600)
	total, e := revenue(dir, servers, 2025)
	if e != nil || total != 300000 || settle(total).Fee != 19000 {
		t.Fatal(total, e)
	}
	if !strings.Contains(get("alice", "/?tab=fees&year=2025&gross=0", 200), "$2,810.00") {
		t.Fatal("ledger")
	}
	if strings.Contains(get("bob", "/?tab=fees&year=2025&gross=0", 200), "$2,810.00") {
		t.Fatal("isolation")
	}
	data, _ = json.Marshal(append(rows, rows[0]))
	os.WriteFile(filepath.Join(dir, "payments.json"), data, 0600)
	if _, err := revenue(dir, servers, 2025); err == nil {
		t.Fatal("duplicate payment")
	}
}
