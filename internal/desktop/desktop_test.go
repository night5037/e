package desktop

import "testing"

func TestDashboardURLs(t *testing.T) {
	for _, port := range []string{"1", "80", "3000", "49152", "65535"} {
		if !validURL("http://127.0.0.1:" + port + "/") {
			t.Errorf("rejected port %s", port)
		}
	}
}

func TestRejectOtherDestinations(t *testing.T) {
	for _, url := range []string{
		"", "https://127.0.0.1:8080/", "http://localhost:8080/",
		"http://127.0.0.2:8080/", "http://0.0.0.0:8080/",
		"http://127.0.0.1:8080@host/", "http://127.0.0.1:8080/?a=/",
		"http://127.0.0.1:8080/#/", "http://127.0.0.1:8080/admin/",
		"http://127.0.0.1:8080//", "http://127.0.0.1:8080", "file:///etc/passwd",
		"http://127.0.0.1:8080/ & echo test/", "http://127.0.0.1:8080/\x00/",
	} {
		if Open(url) == nil {
			t.Errorf("accepted %q", url)
		}
	}
	for _, port := range []string{"", "0", "00", "01", "+1", "-1", " 80", "8 0", "65536", "900000", "80\n", "%32", "１２"} {
		if validURL("http://127.0.0.1:" + port + "/") {
			t.Errorf("accepted port %q", port)
		}
	}
}
