package federation

import (
	"encoding/base64"
	"net/http/httptest"
	"strings"
	"testing"
)

var testKey = base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))

func TestParseAdminKey(t *testing.T) {
	for _, spelling := range []string{testKey, testKey + "=", `"` + testKey + `="`, " " + testKey + " "} {
		if key, err := ParseAdminKey(spelling); err != nil || key != testKey {
			t.Errorf("%q: got %q, %v", spelling, key, err)
		}
	}
	for _, bad := range []string{"change-me", testKey[:42], testKey + "A", strings.Repeat("!", 43)} {
		if _, err := ParseAdminKey(bad); err == nil {
			t.Errorf("%q must be rejected", bad)
		}
	}
}

func TestMatchesAdminKey(t *testing.T) {
	check := func(want bool, values ...string) {
		r := httptest.NewRequest("GET", "/", nil)
		for _, v := range values {
			r.Header.Add("Authorization", v)
		}
		if got := MatchesAdminKey(r, testKey); got != want {
			t.Errorf("%v: got %v", values, got)
		}
	}
	check(true, "Bearer "+testKey)
	check(false)
	check(false, testKey)
	check(false, "Bearer wrong")
	check(false, "Bearer "+testKey, "Bearer "+testKey)
	if MatchesAdminKey(httptest.NewRequest("GET", "/", nil), "") {
		t.Error("an empty key must match nothing")
	}
}

func TestOperatorFrom(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set(OperatorHeader, "usr_1")
	if got := OperatorFrom(r); got != "web-admin:usr_1" {
		t.Errorf("got %q", got)
	}
	r.Header.Set(OperatorHeader, "not a name")
	if got := OperatorFrom(r); got != "web-admin:unknown" {
		t.Errorf("got %q", got)
	}
}
