package demo

import "testing"

func TestFeature3(t *testing.T) {
	if Feature3() != "f3" { t.Fatal("bad f3") }
}
