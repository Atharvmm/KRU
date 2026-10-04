package moderation

import "testing"

func TestCheckAllowsOrdinaryText(t *testing.T) {
	ok := []string{
		"Hello team",
		"classic assignment",
		"passion for design",
		"Scunthorpe",
		"Let's build a kanban board",
	}
	for _, s := range ok {
		if err := Check(s); err != nil {
			t.Errorf("Check(%q) = %v, want nil", s, err)
		}
	}
}

func TestCheckRejectsProfanity(t *testing.T) {
	bad := []string{
		"this is shit",
		"fu ck this",
	}
	for _, s := range bad {
		if err := Check(s); err == nil {
			t.Errorf("Check(%q) = nil, want error", s)
		}
	}
	if err := Check("", "   ", "hello"); err != nil {
		t.Errorf("empty values should be ignored: %v", err)
	}
}
