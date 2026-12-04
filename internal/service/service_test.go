package service

import "testing"

func TestByTargetMatch(t *testing.T) {
	item, ok := ByTarget("myuser.github.io")
	if !ok || item.Name != "GitHub Pages" {
		t.Fatalf("want GitHub Pages, got %v %v", item.Name, ok)
	}
}

func TestByTargetNoMatch(t *testing.T) {
	if _, ok := ByTarget("example.com"); ok {
		t.Fatal("did not expect a match for example.com")
	}
}

func TestUnclaimed(t *testing.T) {
	item, _ := ByTarget("app.herokuapp.com")
	if !item.Unclaimed("<title>No such app</title>") {
		t.Fatal("expected unclaimed match")
	}
	if item.Unclaimed("<title>welcome</title>") {
		t.Fatal("did not expect unclaimed match")
	}
}

func TestCatalogNonEmpty(t *testing.T) {
	if Count() < 20 {
		t.Fatalf("expected a substantial catalog, got %d", Count())
	}
}
