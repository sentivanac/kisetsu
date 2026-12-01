package settings

import (
	"context"
	"testing"
)

func TestLanguage(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestStore(t)
	if l, err := s.Language(ctx); err != nil || l != "" {
		t.Errorf("default = %q, %v", l, err)
	}
	if err := s.SaveLanguage(ctx, "sr"); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.Language(ctx); l != "sr" {
		t.Errorf("saved = %q", l)
	}
	if err := s.SaveLanguage(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.Language(ctx); l != "" {
		t.Errorf("back to the system's = %q", l)
	}
	if err := s.SaveLanguage(ctx, "xx"); err == nil {
		t.Error("unknown language saved")
	}
	for _, bad := range []any{"xx", 3} {
		if err := s.Save(ctx, languageKey, bad); err != nil {
			t.Fatal(err)
		}
		if l, err := s.Language(ctx); err != nil || l != "" {
			t.Errorf("stored %v: %q, %v", bad, l, err)
		}
	}
}
