package members

import "testing"

func TestCapitalizeName(t *testing.T) {
	tests := []struct{ in, want string }{
		{"emily smith", "Emily Smith"},
		{"Emily Smith", "Emily Smith"},
		{"mary-jane watson", "Mary-Jane Watson"},
		{"DeShawn McDonald", "DeShawn McDonald"},
		{"élodie durand", "Élodie Durand"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := capitalizeName(tt.in); got != tt.want {
			t.Errorf("capitalizeName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
