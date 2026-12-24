package diagnostics

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestBoundedHistory(t *testing.T) {
	var j journal
	j.record(Code(255))
	j.record(Recovery)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 32 {
				j.record(Started)
				var b bytes.Buffer
				j.write(&b)
			}
		})
	}
	wg.Wait()
	var b bytes.Buffer
	j.write(&b)
	if strings.Count(b.String(), "preview.started") != 128 || strings.Contains(b.String(), "settings.recovery") || !strings.Contains(b.String(), "129 earlier") {
		t.Fatal("incorrect retention")
	}
}

func TestRedaction(t *testing.T) {
	const marker = "DO-NOT-EXPOSE-FIXTURE"
	HTTPLog().Print(marker)
	req := httptest.NewRequest("GET", "http://localhost/"+marker, nil)
	w := httptest.NewRecorder()
	Protect(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(marker) })).ServeHTTP(w, req)
	var report bytes.Buffer
	Write(&report)
	if w.Code != 500 || strings.Contains(w.Body.String()+report.String(), marker) || !strings.Contains(report.String(), "http.interrupted") || !strings.Contains(report.String(), "http.server_error") {
		t.Fatal("unsafe diagnostic report")
	}
}
