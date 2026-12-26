package main

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const quota = 256 << 20
const itemLimit = 500
const lifetime = 7 * 24 * time.Hour

// Older extensionless files have no expiry. Keep them and their deletion
// capabilities intact. All new objects are marked by a .v2 suffix.
func validID(id string) bool { return len(id) == 32 && strings.Trim(id, "0123456789abcdef") == "" }
func expired(info os.FileInfo, now time.Time) bool {
	return strings.HasSuffix(info.Name(), ".v2") && !info.ModTime().Add(lifetime).After(now)
}

type usage struct {
	Bytes  int64
	Items  int
	Legacy int
}

func (s *service) usage(now time.Time) (usage, error) {
	var u usage
	files, err := os.ReadDir(s.dir)
	if err != nil {
		return u, err
	}
	for _, file := range files {
		name := file.Name()
		if !validID(strings.TrimSuffix(name, ".v2")) || !file.Type().IsRegular() {
			continue
		}
		info, e := file.Info()
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return u, e
		}
		if expired(info, now) && os.Remove(filepath.Join(s.dir, name)) == nil {
			continue
		}
		u.Items++
		u.Bytes += info.Size()
		if validID(name) {
			u.Legacy++
		}
	}
	return u, nil
}
func (s *service) usageView(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
		http.Error(w, "Check session token", 401)
		return
	}
	u, err := s.usage(time.Now())
	if err != nil {
		http.Error(w, "Storage unavailable", 507)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}
func (s *service) room(n int) bool {
	u, err := s.usage(time.Now())
	return err == nil && u.Items < itemLimit && u.Bytes+int64(n) <= quota
}
