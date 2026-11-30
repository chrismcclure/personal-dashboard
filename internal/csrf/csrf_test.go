package csrf

import "testing"

func TestMatches(t *testing.T) {
	if !Matches("abc", "", "abc") {
		t.Fatal("expected form token to match")
	}
	if !Matches("abc", "abc", "other") {
		t.Fatal("expected header token to match")
	}
	if Matches("abc", "nope", "abc") {
		t.Fatal("a present header must not fall back to the form")
	}
	if Matches("", "abc", "abc") || Matches("abc", "", "") {
		t.Fatal("missing token must fail")
	}
}

func TestNewTokenIsStableLength(t *testing.T) {
	first, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if first == "" || first == second || len(first) < 40 {
		t.Fatalf("unexpected tokens %q %q", first, second)
	}
}
