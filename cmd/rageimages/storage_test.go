package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRetentionAndLegacy(t *testing.T) {
	s := &service{t.TempDir(), "new", make(chan struct{}, 1), reviewQueue{}}
	now := time.Now()
	for _, suffix := range []string{"", ".v2"} {
		id := secret(16)
		p := filepath.Join(s.dir, id+suffix)
		if err := os.WriteFile(p, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, now.Add(-2*lifetime), now.Add(-2*lifetime)); err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("GET", origin+"/i/"+id, nil)
		r.SetPathValue("id", id)
		f := s.open(r)
		if (f == nil) != (suffix == ".v2") {
			t.Fatal("expiry")
		}
		if f != nil {
			f.Close()
		}
	}
	u, err := s.usage(now)
	if err != nil || u.Items != 1 || u.Legacy != 1 || s.room(quota) || !s.room(1024) {
		t.Fatal(u, err)
	}
}
