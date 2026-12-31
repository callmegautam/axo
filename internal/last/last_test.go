package last

import "testing"

func TestRedact(t *testing.T) {
	cases := map[string]string{
		"postgres://me:hunter22@db:5432/app":  "postgres://me:[hidden]@db:5432/app",
		"DB_PASSWORD=hunter22":                "DB_PASSWORD=[hidden]",
		`"apiKey": "abcd1234"`:                `"apiKey": "[hidden]"`,
		"Authorization: Bearer abcdefghijklm": "Authorization: Bearer [hidden]",
		"token ghp_abcdefghijklmnopqrstuvwx":  "token [hidden]",
		"nothing secret here":                 "nothing secret here",
	}
	for input, want := range cases {
		if got, _ := Redact(input); got != want {
			t.Errorf("Redact(%q) = %q, want %q", input, got, want)
		}
	}
}
