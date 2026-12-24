package main

import "testing"

func TestExclusiveData(t *testing.T) {
	dir := t.TempDir()
	first, err := acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := acquire(dir); err == nil {
		other.Close()
		t.Fatal("second writer allowed")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	next, err := acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	next.Close()
}
