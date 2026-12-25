// Neo Arcadia Dream Ltd. · Neo Multiverse Creator Studio · see LICENSE.
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Asset struct {
	SourceID      string `json:",omitempty"`
	ID, Name, Ext string
	Size, Price   int64
	SHA256        string
	Private       bool
	Declaration   *Declaration `json:",omitempty"`
}
type Server struct {
	ID, Name        string
	Capacity, Chunk int
	Log             string
	Assets          []Asset
}

const limit = 20 << 20

var namePattern = regexp.MustCompile(`^[\p{L}\p{M}\p{N} _-]{1,48}$`)

func unique() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
func find(servers []Server, id string) *Server {
	for i := range servers {
		if servers[i].ID == id {
			return &servers[i]
		}
	}
	return nil
}
func load(dir string) ([]Server, error) {
	var servers []Server
	data, err := os.ReadFile(filepath.Join(dir, "servers.json"))
	if os.IsNotExist(err) {
		return servers, nil
	}
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(data, &servers)
	return servers, err
}
func save(dir string, servers []Server) error {
	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, unique()+".tmp")
	defer os.Remove(path)
	if err = os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	return os.Rename(path, filepath.Join(dir, "servers.json"))
}

func (s Server) env() string {
	return fmt.Sprintf("MCGAME_SERVER_NAME=%s\nMCGAME_GATEWAY_MODE=monolith\nMCGAME_RTMP_MAX_CONNECTIONS=%d\nMCGAME_RTMP_CHUNK_SIZE=%d\nMCGAME_LOGGING_LEVEL=%s\n", s.Name, s.Capacity, s.Chunk, s.Log)
}
func settings(r *http.Request, s *Server) error {
	name := strings.TrimSpace(r.PostFormValue("name"))
	cap, _ := strconv.Atoi(r.PostFormValue("capacity"))
	chunk, _ := strconv.Atoi(r.PostFormValue("chunk"))
	level := r.PostFormValue("level")
	if !namePattern.MatchString(name) || cap < 1 || cap > 10000 || (chunk != 1024 && chunk != 4096 && chunk != 8192) || (level != "debug" && level != "info" && level != "warn") {
		return errors.New("Kiểm tra tên, giới hạn kết nối và cấu hình máy chủ.")
	}
	s.Name, s.Capacity, s.Chunk, s.Log = name, cap, chunk, level
	return nil
}

func price(r *http.Request) (int64, error) {
	if len(r.PostForm["private"]) > 1 || len(r.PostForm["billing"]) > 1 {
		return 0, errors.New("Chỉ chọn một chế độ chia sẻ và giá.")
	}
	if r.PostForm.Has("private") {
		if r.PostForm.Get("private") != "1" || r.PostForm.Has("billing") || r.PostForm.Get("price") != "" {
			return 0, errors.New("Asset Private không được bán hoặc đặt giá.")
		}
		return 0, nil
	}
	if r.PostFormValue("billing") == "free" {
		return 0, nil
	}
	n, err := cents(r.PostFormValue("price"))
	if err != nil || n < 20 || n > 2000 || r.PostFormValue("billing") != "paid" {
		return 0, errors.New("Giá mỗi asset phải từ 0,20 đến 20 USD/tháng.")
	}
	return n, nil
}
func validAsset(ext string, b []byte) bool {
	switch ext {
	case ".json":
		return json.Valid(b)
	case ".png", ".jpg", ".jpeg", ".gif":
		c, kind, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil || c.Width < 1 || c.Height < 1 || int64(c.Width)*int64(c.Height) > 16000000 {
			return false
		}
		if ext == ".jpg" {
			ext = ".jpeg"
		}
		if "."+kind != ext {
			return false
		}
		_, _, err = image.Decode(bytes.NewReader(b))
		return err == nil
	case ".ogg":
		return len(b) > 27 && string(b[:4]) == "OggS"
	case ".mp3":
		return http.DetectContentType(b) == "audio/mpeg"
	}
	return false
}
func (index catalog) upload(dir string, r *http.Request, s *Server, n int64) (string, error) {
	claim, err := declare(dir, r)
	if err != nil {
		return "", err
	}
	file, h, err := r.FormFile("file")
	if err != nil {
		return "", errors.New("Chọn tệp cần tải.")
	}
	defer file.Close()
	ext := strings.ToLower(filepath.Ext(h.Filename))
	b, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(b) == 0 || len(b) > limit || !validAsset(ext, b) {
		return "", errors.New("Tệp trống, quá 20 MiB hoặc sai định dạng.")
	}
	sum := sha256.Sum256(b)
	digest := hex.EncodeToString(sum[:])
	a := Asset{ID: unique(), Name: filepath.Base(h.Filename), Ext: ext, Size: int64(len(b)), Price: n, SHA256: digest, Private: r.PostForm.Has("private"), Declaration: claim}
	if err := index.check(a.key(dir), "", n); err != nil {
		return "", err
	}
	path := filepath.Join(dir, a.ID+".blob")
	if err = os.WriteFile(path, b, 0600); err != nil {
		os.Remove(path)
		return "", errors.New("Không lưu được tệp.")
	}
	s.Assets = append(s.Assets, a)
	return path, nil
}
