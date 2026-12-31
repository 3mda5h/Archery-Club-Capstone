package events

import (
	"regexp"
	"testing"
)

func TestGenerateCode(t *testing.T) {
	code, err := GenerateCode()
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[A-Z0-9]{5}$`).MatchString(code) {
		t.Errorf("bad code %q", code)
	}
	t.Log("sample code:", code)
}
