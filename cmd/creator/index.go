// Neo Arcadia Dream Ltd. · SHA-256 catalog for the single-process Creator store.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type catalog map[string]map[string]int64

type scanReport struct {
	Assets, Contents, Duplicates, Updated int
}

var assetID = regexp.MustCompile(`^[a-f0-9]{32}$`)
var errDuplicate = errors.New("Nội dung này đã có với giá thấp hơn hoặc bằng. Chỉ nhận bản trùng có giá thấp hơn mức thấp nhất hiện tại.")

func (c catalog) put(dir string, a Asset) {
	key := a.key(dir)
	if c[key] == nil {
		c[key] = make(map[string]int64)
	}
	c[key][a.ID] = a.Price
}

func (c catalog) check(hash, exclude string, price int64) error {
	for id, other := range c[hash] {
		if id != exclude && price >= other {
			return errDuplicate
		}
	}
	return nil
}

func fileDigest(dir string, a Asset) (string, error) {
	if !assetID.MatchString(a.ID) || a.Size < 1 || a.Size > limit || a.Price < 0 || a.Price > 2000 {
		return "", errors.New("invalid asset metadata")
	}
	path := filepath.Join(dir, a.ID+".blob")
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() != a.Size {
		return "", fmt.Errorf("invalid blob %s", a.ID)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, limit+1))
	if err != nil {
		return "", err
	}
	digest := hex.EncodeToString(h.Sum(nil))
	if n != a.Size || (a.SHA256 != "" && a.SHA256 != digest) {
		return "", fmt.Errorf("content mismatch %s", a.ID)
	}
	return digest, nil
}

func (s *studio) scan() (scanReport, error) {
	s.index = nil
	var stats scanReport
	next := make(catalog)
	seen := make(map[string]bool)
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return stats, err
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "account-") {
			continue
		}
		if !entry.IsDir() {
			return stats, fmt.Errorf("invalid account directory %s", entry.Name())
		}
		dir := filepath.Join(s.root, entry.Name())
		servers, err := load(dir)
		if err != nil {
			return stats, err
		}
		dirty := false
		for _, server := range servers {
			for i := range server.Assets {
				a := &server.Assets[i]
				if seen[a.ID] {
					return stats, fmt.Errorf("duplicate asset ID %s", a.ID)
				}
				seen[a.ID] = true
				digest, err := fileDigest(dir, *a)
				if err != nil {
					return stats, err
				}
				if a.SHA256 == "" {
					a.SHA256 = digest
					dirty = true
					stats.Updated++
				}
				stats.Assets++
				next.put(dir, *a)
			}
		}
		if dirty {
			if err := save(dir, servers); err != nil {
				return stats, err
			}
		}
	}
	stats.Contents = len(next)
	stats.Duplicates = stats.Assets - stats.Contents
	s.index = next
	return stats, nil
}
