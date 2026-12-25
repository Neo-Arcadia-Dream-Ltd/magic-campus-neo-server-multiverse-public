// Neo Arcadia Dream Ltd. · Neo Multiverse Creator Studio · see LICENSE.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const maxRevenue int64 = 90_000_000_000_000_000

var dollars = regexp.MustCompile(`^[0-9]{1,15}([.,][0-9]{1,2})?$`)

func cents(s string) (int64, error) {
	if !dollars.MatchString(s) {
		return 0, errors.New("Số tiền USD không hợp lệ hoặc quá hai chữ số thập phân.")
	}
	a, b, _ := strings.Cut(strings.ReplaceAll(s, ",", "."), ".")
	n, _ := strconv.ParseInt(a+(b + "00")[:2], 10, 64)
	if n > maxRevenue {
		return 0, errors.New("Số tiền vượt giới hạn tính toán.")
	}
	return n, nil
}

func usd(n int64) string {
	s := strconv.FormatInt(n/100, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return fmt.Sprintf("$%s.%02d", s, n%100)
}

type band struct {
	Label           string
	Rate, Base, Fee int64
}
type report struct {
	Gross, Fee, Net int64
	Bands           []band
}

func settle(n int64) report {
	r := report{Gross: n}
	for i, rate := range []int64{1, 10, 8, 5} {
		base := max(n-int64(i)*100000, 0)
		if i < 3 {
			base = min(base, 100000)
		}
		fee := (base*rate + 50) / 100
		label := []string{"1.000 USD đầu", "1.000 – 2.000 USD", "2.000 – 3.000 USD", "Trên 3.000 USD"}[i]
		r.Bands = append(r.Bands, band{label, rate, base, fee})
		r.Fee += fee
	}
	r.Net = n - r.Fee
	return r
}

type payment struct {
	ID, ServerID string
	Year         int
	Cents        int64
}

func revenue(dir string, servers []Server, year int) (int64, error) {
	data, err := os.ReadFile(filepath.Join(dir, "payments.json"))
	if err != nil {
		return 0, err
	}
	var entries []payment
	if err = json.Unmarshal(data, &entries); err != nil {
		return 0, err
	}
	known := map[string]bool{}
	for _, s := range servers {
		known[s.ID] = true
	}
	seen := map[string]bool{}
	var total int64
	for _, p := range entries {
		if p.ID == "" || seen[p.ID] || !known[p.ServerID] || p.Year < 2000 || p.Year > 9999 || p.Cents > maxRevenue || p.Cents < -maxRevenue {
			return 0, errors.New("invalid ledger")
		}
		seen[p.ID] = true
		if p.Year == year {
			total += p.Cents
			if total > maxRevenue || total < -maxRevenue {
				return 0, errors.New("ledger overflow")
			}
		}
	}
	if total < 0 {
		return 0, errors.New("negative balance")
	}
	return total, nil
}
