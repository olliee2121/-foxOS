package diag

import "testing"

func TestRedact(t *testing.T) {
	got := Redact("path /home/alex/Documents token=secretvalue serial:12345")
	for _, bad := range []string{"/home/alex", "secretvalue", "12345"} {
		if contains(got, bad) {
			t.Fatalf("sensitive value remained: %s", got)
		}
	}
}
func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
