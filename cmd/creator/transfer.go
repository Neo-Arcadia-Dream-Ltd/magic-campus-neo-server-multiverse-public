// Neo Arcadia Dream Ltd. · component storage and local handoff to Windows WinHTTP.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type component struct {
	Server Server
	Asset  *Asset
	Data   []byte
}
type transport struct{ exe, origin, token, digest string }

var uploaderDigest string

func configuredTransport() *transport {
	origin := os.Getenv("NEO_UPLOAD_ORIGIN")
	token := os.Getenv("NEO_UPLOAD_TOKEN")
	path, err := os.Executable()
	u, e := url.Parse(origin)
	if err != nil || e != nil || u.Scheme != "https" || u.Host == "" || origin != "https://"+u.Host || token == "" || strings.ContainsAny(token, "\r\n") {
		return nil
	}
	return &transport{filepath.Join(filepath.Dir(path), "neo-upload.exe"), origin, token, uploaderDigest}
}

func (t transport) send(ctx context.Context, dir string, server Server, file string) error {
	if err := verifyUploader(t.exe, t.digest); err != nil {
		return err
	}
	c := component{Server: server}
	c.Server.Assets = nil
	if file != "" {
		for _, a := range server.Assets {
			if a.ID == file && a.Declaration != nil {
				if _, err := fileDigest(dir, a); err != nil {
					return err
				}
				b, err := os.ReadFile(filepath.Join(dir, a.ID+".blob"))
				if err != nil {
					return err
				}
				c.Asset = &a
				c.Data = b
				break
			}
		}
		if c.Asset == nil {
			return errors.New("missing asset declaration")
		}
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 75*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, t.exe, t.origin)
	cmd.Stdin = io.MultiReader(strings.NewReader(t.token+"\n"), bytes.NewReader(payload))
	cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot")}
	return cmd.Run()
}

func verifyUploader(path, expected string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != expected {
		return errors.New("untrusted uploader build")
	}
	return nil
}

func (s *studio) receive(w http.ResponseWriter, r *http.Request, dir, id string) {
	var c component
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 29<<20))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF || !assetID.MatchString(c.Server.ID) || len(c.Server.Assets) > 0 {
		http.Error(w, "Invalid component", 400)
		return
	}
	srv := Server{ID: c.Server.ID}
	fields := url.Values{"name": {c.Server.Name}, "capacity": {strconv.Itoa(c.Server.Capacity)}, "chunk": {strconv.Itoa(c.Server.Chunk)}, "level": {c.Server.Log}}
	if settings(&http.Request{PostForm: fields}, &srv) != nil {
		http.Error(w, "Invalid settings", 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.index == nil {
		if _, err := s.scan(); err != nil {
			http.Error(w, "Unavailable", 503)
			return
		}
	}
	servers, err := load(dir)
	if err != nil {
		http.Error(w, "Unavailable", 503)
		return
	}
	dest := find(servers, srv.ID)
	if dest == nil {
		servers = append(servers, srv)
		dest = &servers[len(servers)-1]
	}
	a := c.Asset
	if a == nil {
		if len(c.Data) > 0 {
			http.Error(w, "Invalid configuration", 400)
			return
		}
		srv.Assets = dest.Assets
		*dest = srv
		if save(dir, servers) != nil {
			http.Error(w, "Storage error", 500)
			return
		}
		w.WriteHeader(204)
		return
	}
	digest := sha256.Sum256(c.Data)
	if !assetID.MatchString(a.ID) || a.Declaration == nil || a.Size != int64(len(c.Data)) || len(c.Data) > limit || a.SHA256 != hex.EncodeToString(digest[:]) ||
		len(a.Name) > 255 || strings.ContainsAny(a.Name, "/\\\r\n\x00") || strings.ToLower(filepath.Ext(a.Name)) != a.Ext || !validAsset(a.Ext, c.Data) ||
		a.Price < 0 || (a.Price > 0 && (a.Private || a.Price < 20 || a.Price > 2000)) {
		http.Error(w, "Invalid asset", 400)
		return
	}
	claim := a.Declaration
	if !claim.Confirmed || claim.Statement != localized[claim.Language].words["pledge"] || claim.Statement == "" {
		http.Error(w, "Missing agreement", 400)
		return
	}
	form := url.Values{"rights": {claim.Category}, "confirm": {"yes"}, "locale": {claim.Language}}
	a.Declaration, err = declare(dir, &http.Request{PostForm: form})
	if err != nil || a.Declaration.Account != id {
		http.Error(w, "Invalid declaration", 400)
		return
	}
	a.SourceID = a.ID
	for i, stored := range dest.Assets {
		if stored.SourceID != a.SourceID {
			continue
		}
		if stored.SHA256 != a.SHA256 || stored.Declaration == nil || stored.Declaration.Category != a.Declaration.Category {
			http.Error(w, "Content or rights changed", 409)
			return
		}
		if (stored.Private != a.Private || a.Price > stored.Price) && s.index.check(a.key(dir), stored.ID, a.Price) != nil {
			http.Error(w, "Duplicate", 409)
			return
		}
		storedKey := stored.key(dir)
		stored.Private, stored.Price = a.Private, a.Price
		dest.Assets[i] = stored
		if save(dir, servers) != nil {
			http.Error(w, "Storage error", 500)
			return
		}
		delete(s.index[storedKey], stored.ID)
		if len(s.index[storedKey]) == 0 {
			delete(s.index, storedKey)
		}
		s.index.put(dir, stored)
		w.WriteHeader(204)
		return
	}
	if s.index.check(a.key(dir), "", a.Price) != nil {
		http.Error(w, "Duplicate", 409)
		return
	}
	a.ID = unique()
	path := filepath.Join(dir, a.ID+".blob")
	dest.Assets = append(dest.Assets, *a)
	if os.WriteFile(path, c.Data, 0600) != nil || save(dir, servers) != nil {
		os.Remove(path)
		http.Error(w, "Storage error", 500)
		return
	}
	s.index.put(dir, *a)
	w.WriteHeader(201)
}
