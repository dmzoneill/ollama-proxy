package cmdexec

import "testing"

func TestCommandAllowlist(t *testing.T) {
	allowedNames := []string{"nvidia-smi", "pgrep", "sensors", "pw-cli", "pactl"}
	for _, name := range allowedNames {
		if _, err := Command(name, "--version"); err != nil {
			t.Errorf("expected %q to be allowlisted, got error: %v", name, err)
		}
	}

	if _, err := Command("sh", "-c", "true"); err == nil {
		t.Error("expected non-allowlisted command to be rejected")
	}
	if _, err := Command("sensors", "bad\x00arg"); err == nil {
		t.Error("expected NUL argument to be rejected")
	}
}
