package convert

import (
	"strings"
	"testing"
	"time"
)

func TestConversions(t *testing.T) {
	if got, _ := Base64("aGk", true, false); got != "hi" {
		t.Errorf("base64: %q", got)
	}
	if got, _ := Hash(strings.NewReader("test"), GuessAlgorithm(strings.Repeat("a", 64))); !strings.HasPrefix(got, "9f86d081") {
		t.Errorf("hash: %q", got)
	}
	got, err := Time("1798675200000", nil, time.Unix(0, 0).UTC())
	if err != nil || !strings.Contains(got, "unix   1798675200\n") {
		t.Errorf("time: %q %v", got, err)
	}
	token := "eyJhbGciOiJub25lIn0.eyJleHAiOjF9."
	if got, err := JWT(token, time.Now()); err != nil || !strings.Contains(got, "(expired)") {
		t.Errorf("jwt: %q %v", got, err)
	}
	if id := UUID(true, time.Now()); len(id) != 36 || id[14] != '7' {
		t.Errorf("uuid: %q", id)
	}
	if _, err := JSON("{\n\"a\": }"); err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("json: %v", err)
	}
}
