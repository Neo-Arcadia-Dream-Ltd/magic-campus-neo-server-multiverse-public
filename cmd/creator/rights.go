// Neo Arcadia Dream Ltd. · Asset declarations are supplied by the uploader.
package main

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type Declaration struct {
	Confirmed                              bool
	Category, Statement, Account, Language string
	AcceptedAt                             time.Time
}

func declare(dir string, r *http.Request) (*Declaration, error) {
	values := r.PostForm
	if len(values["rights"]) != 1 {
		return nil, errors.New("Chọn đúng một loại quyền đối với asset.")
	}
	category := values.Get("rights")
	switch category {
	case "Public Domain", "My copyright", "Resell Copyright":
	default:
		return nil, errors.New("Loại quyền không hợp lệ.")
	}
	if len(values["confirm"]) != 1 || values.Get("confirm") != "yes" {
		return nil, errors.New("Bạn cần xác nhận lời khai trước khi tải lên.")
	}
	code := values.Get("locale")
	l, ok := localized[code]
	if !ok || len(values["locale"]) != 1 {
		return nil, errors.New("Chọn ngôn ngữ hợp lệ.")
	}
	return &Declaration{Confirmed: true, Category: category, Statement: l.words["pledge"], Language: code, Account: strings.TrimPrefix(filepath.Base(dir), "account-"), AcceptedAt: time.Now().UTC()}, nil
}

func (a Asset) key(dir string) string {
	if a.Private {
		return filepath.Base(dir) + ":" + a.SHA256
	}
	return a.SHA256
}
