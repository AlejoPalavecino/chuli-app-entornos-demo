package demo

import "testing"

func TestHotfix(t *testing.T) {
	if Hotfix() != "fixed" { t.Fatal("bad hotfix") }
}
