package demo

import "testing"

func TestFeature2(t *testing.T) {
	if Feature2() != "f2" { t.Fatal("bad f2") }
}
