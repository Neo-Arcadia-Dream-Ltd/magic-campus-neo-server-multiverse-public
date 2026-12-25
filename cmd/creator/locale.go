package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

type language struct{ Code, Name string }

var languages = []language{{"vi", "Tiếng Việt"}, {"en", "English"}, {"zh-Hans", "简体中文"}, {"es", "Español"}, {"hi", "हिन्दी"}}

type dictionary map[string]string
type translation struct {
	words dictionary
	page  *template.Template
}

var localized = buildTranslations()

func buildTranslations() map[string]translation {
	data, err := web.ReadFile("messages.txt")
	if err != nil {
		panic(err)
	}
	result := map[string]translation{}
	for i, lang := range languages {
		words := dictionary{}
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			fields := strings.Split(strings.TrimSpace(line), "|")
			if len(fields) != len(languages)+1 || fields[i+1] == "" {
				panic(line)
			}
			words[fields[0]] = fields[i+1]
			words[fields[1]] = fields[i+1]
		}
		funcs := template.FuncMap{
			"usd": usd, "decimal": func(n int64) string { return fmt.Sprintf("%d.%02d", n/100, n%100) },
			"size": func(n int64) string { return fmt.Sprintf("%.1f KiB", float64(n)/1024) },
			"t": func(k string) string {
				if words[k] == "" {
					panic(k)
				}
				return words[k]
			},
			"translate": func(k string) string { return words[k] },
			"blank":     func() Asset { return Asset{} },
			"lang":      func() string { return lang.Code },
			"languages": func() []language { return languages },
		}
		result[lang.Code] = translation{words, template.Must(template.New("studio.html").Funcs(funcs).ParseFS(web, "studio.html"))}
	}
	return result
}
func languageFor(w http.ResponseWriter, r *http.Request) string {
	if code := r.URL.Query().Get("lang"); r.Method == "GET" && localized[code].page != nil {
		http.SetCookie(w, &http.Cookie{Name: "neo_lang", Value: code, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 31536000})
		return code
	}
	if c, err := r.Cookie("neo_lang"); err == nil && localized[c.Value].page != nil {
		return c.Value
	}
	return "vi"
}
func (l translation) message(raw string) string {
	if raw == errDuplicate.Error() {
		return l.words["duplicate"]
	}
	if msg := l.words[raw]; msg != "" {
		return msg
	}
	if l.words["local"] == "Bản cục bộ" {
		return raw
	}
	return l.words["invalid"]
}
