package demo

import "testing"

func TestStatus(t *testing.T) {
	if Status() != "ok" {
		t.Fatal("unexpected status")
	}
}
