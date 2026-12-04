package scan

import "testing"

func TestParentDomain(t *testing.T) {
	if got := parentDomain("blog.shop.example.com"); got != "shop.example.com" {
		t.Fatalf("want shop.example.com, got %s", got)
	}
	if got := parentDomain("example.com"); got != "com" {
		t.Fatalf("want com, got %s", got)
	}
	if got := parentDomain("localhost"); got != "" {
		t.Fatalf("want empty for a single label, got %s", got)
	}
}
