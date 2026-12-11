package demo

import "testing"

func TestFeature1(t *testing.T) {
	if Feature1() != "f1" { t.Fatal("bad f1") }
}
