package command

import "testing"

func BenchmarkPollingDirectories(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Directory(true)
		Directory(false)
	}
}
func TestIndependentDirectories(t *testing.T) {
	for _, active := range []bool{true, false} {
		a := Directory(active)
		expected := a[0]
		a[0] = "edited"
		if Directory(active)[0] != expected {
			t.Fatal("poller modified shared data")
		}
	}
}
