// Neo Arcadia Dream Ltd. · Neo Multiverse Creator Studio · see LICENSE.
package main

import (
	"crypto/subtle"
	"embed"
	"errors"
	"flag"
	"fmt"

	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"time"
)

//go:embed studio.html style.css privacy.ts messages.txt
var web embed.FS
var accountID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

type studio struct {
	uploader          *transport
	root, origin, key string
	mu                sync.Mutex
	index             catalog
}
type view struct {
	CanSend                            bool
	Account, Tab, Notice, Error, Input string
	Year, Count                        int
	Servers                            []Server
	Current                            *Server
	Preview, Actual                    report
	Connected                          bool
}

func main() {
	scanOnly := flag.Bool("scan-assets", false, "Verify and index stored Creator assets, then exit")
	flag.Parse()
	dir := os.Getenv("NEO_DATA")
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		dir = filepath.Join(base, "NeoMultiverse", "Creator")
	}
	const addr = "127.0.0.1:8787"
	s := &studio{root: dir, origin: os.Getenv("NEO_ORIGIN"), key: os.Getenv("NEO_GATEWAY_KEY")}
	if s.key == "" && s.origin == "" {
		s.origin = "http://" + addr
		s.uploader = configuredTransport()
	} else {
		u, err := url.Parse(s.origin)
		if len(s.key) < 32 || err != nil || u.Scheme != "https" || u.Host == "" || s.origin != "https://"+u.Host {
			log.Fatal("Set HTTPS NEO_ORIGIN and NEO_GATEWAY_KEY (32+ characters) together")
		}
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	if err := os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	report, err := s.scan()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("SHA-256: %+v", report)
	if *scanOnly {
		return
	}
	log.Println(s.origin, dir)
	srv := http.Server{Addr: addr, Handler: s, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 90 * time.Second, WriteTimeout: 100 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(srv.Serve(listener))
}

func (s *studio) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'")
	code := languageFor(w, r)
	locale := localized[code]
	page := locale.page
	w.Header().Set("Content-Language", code)
	id := "local"
	if s.key != "" {
		id = r.Header.Get("X-Neo-Account")
		if !accountID.MatchString(id) || id == "local" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Neo-Key")), []byte(s.key)) != 1 {
			http.Error(w, locale.message("Unauthorized"), 401)
			return
		}
	} else if r.Host != "127.0.0.1:8787" {
		http.Error(w, locale.message("Local only"), 403)
		return
	}
	receiver := s.key != "" && r.URL.Path == "/v1/components" && r.Method == "POST" && r.Header.Get("Origin") == "" && r.Header.Get("Content-Type") == "application/json"
	if r.Method == "POST" && !receiver && r.Header.Get("Origin") != s.origin {
		http.Error(w, locale.message("Forbidden"), 403)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/style.css" {
		http.ServeFileFS(w, r, web, "style.css")
		return
	}
	if r.Method == "GET" && r.URL.Path == "/privacy.js" {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		http.ServeFileFS(w, r, web, "privacy.ts")
		return
	}
	if r.Method != "GET" && r.Method != "POST" {
		http.Error(w, locale.message("Method"), 405)
		return
	}
	dir := filepath.Join(s.root, "account-"+id)
	if os.MkdirAll(dir, 0700) != nil {
		http.Error(w, locale.message("Storage unavailable"), 500)
		return
	}
	if receiver {
		s.receive(w, r, dir, id)
		return
	}
	if r.Method == "POST" {
		r.Body = http.MaxBytesReader(w, r.Body, limit+65536)
		var err error
		if r.URL.Path == "/upload" {
			err = r.ParseMultipartForm(1 << 20)
		} else {
			err = r.ParseForm()
		}
		if err != nil {
			http.Error(w, locale.message("Tệp quá 20 MiB hoặc biểu mẫu không hợp lệ."), 400)
			return
		}
	}
	if r.Method == "POST" && r.URL.Path == "/send" {
		if s.uploader == nil {
			http.NotFound(w, r)
			return
		}
		s.mu.Lock()
		snapshot, err := load(dir)
		s.mu.Unlock()
		selected := find(snapshot, r.PostForm.Get("id"))
		if err != nil || selected == nil {
			http.NotFound(w, r)
			return
		}
		file := r.PostForm.Get("file")
		tab := "servers"
		if file != "" {
			tab = "assets"
		}
		state := "sent"
		if err = s.uploader.send(r.Context(), dir, *selected, file); err != nil {
			state = "failed"
		}
		http.Redirect(w, r, "/?tab="+tab+"&id="+selected.ID+"&transfer="+state, 303)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method == "POST" && r.URL.Path == "/scan" {
		if s.key != "" {
			http.NotFound(w, r)
			return
		}
		stats, err := s.scan()
		if err != nil {
			log.Print(err)
			http.Error(w, locale.message("Không thể xác minh kho asset. Hãy kiểm tra tệp và nhật ký."), 503)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/?tab=assets&scan=%d&duplicates=%d", stats.Assets, stats.Duplicates), 303)
		return
	}
	if s.index == nil && r.Method == "POST" {
		if _, err := s.scan(); err != nil {
			log.Print(err)
			http.Error(w, locale.message("Không thể xác minh kho asset."), 503)
			return
		}
	}
	servers, err := load(dir)
	if err != nil {
		http.Error(w, locale.message("Cannot read servers"), 500)
		return
	}
	q := r.URL.Query()
	target := q.Get("id")
	if r.Method == "POST" {
		target = r.PostFormValue("id")
	}
	current := find(servers, target)
	if target != "" && current == nil {
		http.NotFound(w, r)
		return
	}
	if current == nil && len(servers) > 0 {
		current = &servers[0]
	}
	if r.Method == "GET" && current != nil {
		if r.URL.Path == "/config" {
			w.Header().Set("Content-Disposition", "attachment; filename=neo-"+current.ID+".env")
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, current.env())
			return
		}
		if r.URL.Path == "/asset" {
			for _, a := range current.Assets {
				if a.ID == q.Get("file") {
					w.Header().Set("Content-Disposition", "attachment; filename="+a.ID+a.Ext)
					w.Header().Set("Content-Type", "application/octet-stream")
					http.ServeFile(w, r, filepath.Join(dir, a.ID+".blob"))
					return
				}
			}
			http.NotFound(w, r)
			return
		}
	}
	if r.Method == "POST" {
		if target == "" && r.URL.Path != "/create" {
			http.Error(w, locale.message("Chọn server."), 400)
			return
		}
		next, err := s.index.change(dir, r, servers, current)
		if err != nil {
			if errors.Is(err, errDuplicate) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusConflict)
				v := view{Account: id, Tab: "assets", Servers: servers, Current: current, Error: locale.message(err.Error())}
				for _, server := range servers {
					v.Count += len(server.Assets)
				}
				if err := page.Execute(w, v); err != nil {
					log.Print(err)
				}
				return
			}
			http.Error(w, locale.message(err.Error()), 400)
			return
		}
		http.Redirect(w, r, next, 303)
		return
	}
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	year := time.Now().In(time.FixedZone("VN", 7*3600)).Year()
	if y, e := strconv.Atoi(q.Get("year")); e == nil && y >= 2000 && y <= year {
		year = y
	}
	v := view{Account: id, Servers: servers, Current: current, Year: year, Tab: q.Get("tab"), Input: q.Get("gross")}
	if v.Tab != "assets" && v.Tab != "fees" {
		v.Tab = "servers"
	}
	if q.Has("new") {
		v.Current = nil
		v.Tab = "servers"
	}
	for _, server := range servers {
		v.Count += len(server.Assets)
	}
	if q.Has("saved") {
		v.Notice = locale.words["success"]
	}
	v.CanSend = s.uploader != nil
	if v.CanSend && q.Get("transfer") == "sent" {
		v.Notice = locale.words["sent"]
	}
	if v.CanSend && q.Get("transfer") == "failed" {
		v.Error = locale.words["failed"]
	}
	if q.Has("scan") && s.key == "" {
		count, _ := strconv.Atoi(q.Get("scan"))
		dups, _ := strconv.Atoi(q.Get("duplicates"))
		v.Notice = fmt.Sprintf(locale.words["scanned"], count, dups)
	}
	if v.Tab == "fees" {
		total, e := revenue(dir, servers, year)
		if e == nil {
			v.Connected = true
			v.Actual = settle(total)
		} else if !os.IsNotExist(e) {
			v.Error = locale.words["badData"]
		}
		if !q.Has("gross") {
			v.Input = "3000"
		}
		n, e := cents(v.Input)
		if e != nil {
			v.Error = locale.message(e.Error())
		} else {
			v.Preview = settle(n)
		}
	}
	if err = page.Execute(w, v); err != nil {
		log.Print(err)
	}
}

func (index catalog) change(dir string, r *http.Request, servers []Server, current *Server) (string, error) {
	tab := "servers"
	var blob string
	var changed *Asset
	var oldKey string
	switch r.URL.Path {
	case "/create", "/edit":
		var draft Server
		if r.URL.Path == "/create" {
			draft.ID = unique()
			current = &draft
		}
		if err := settings(r, current); err != nil {
			return "", err
		}
		if r.URL.Path == "/create" {
			servers = append(servers, draft)
		}
	case "/upload", "/price":
		tab = "assets"
		n, err := price(r)
		if err != nil {
			return "", err
		}
		if r.URL.Path == "/upload" {
			blob, err = index.upload(dir, r, current, n)
			if err != nil {
				return "", err
			}
			changed = &current.Assets[len(current.Assets)-1]
		} else {
			ok := false
			for i, a := range current.Assets {
				if a.ID == r.PostFormValue("file") {
					private := r.PostForm.Has("private")
					if a.Private && !private && r.PostForm.Get("visibility") != "explicit" {
						return "", errors.New("Cần xác nhận thay đổi chế độ Private.")
					}
					oldKey = a.key(dir)
					a.Private = private
					if n > a.Price || oldKey != a.key(dir) {
						if err := index.check(a.key(dir), a.ID, n); err != nil {
							return "", err
						}
					}
					current.Assets[i].Price = n
					current.Assets[i].Private = private
					changed = &current.Assets[i]
					ok = true
				}
			}
			if !ok {
				return "", errors.New("Không tìm thấy asset.")
			}
		}
	default:
		return "", errors.New("Thao tác không hợp lệ.")
	}
	if err := save(dir, servers); err != nil {
		if blob != "" {
			os.Remove(blob)
		}
		return "", errors.New("Không thể lưu cấu hình.")
	}
	if changed != nil {
		if oldKey != "" && oldKey != changed.key(dir) {
			delete(index[oldKey], changed.ID)
			if len(index[oldKey]) == 0 {
				delete(index, oldKey)
			}
		}
		index.put(dir, *changed)
	}
	return "/?tab=" + tab + "&id=" + current.ID + "&saved=1", nil
}
