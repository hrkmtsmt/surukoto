package config

import "testing"

func TestLookup(t *testing.T) {
	if k, err := Lookup(FocusLimit); err != nil || k.Name != FocusLimit {
		t.Fatalf("got %+v, %v", k, err)
	}

	if _, err := Lookup("foo"); err == nil || err.Error() != "unknown config key: foo" {
		t.Fatalf("got %v", err)
	}
}

func TestFocusLimitValidation(t *testing.T) {
	k, _ := Lookup(FocusLimit)

	if err := k.Validate("3"); err != nil {
		t.Fatalf("3: %v", err)
	}

	for _, v := range []string{"0", "-1", "abc", ""} {
		want := "invalid value for focus.limit: " + v + " (must be a positive integer)"

		if err := k.Validate(v); err == nil || err.Error() != want {
			t.Fatalf("%q: got %v", v, err)
		}
	}
}

func TestParseFocusLimit(t *testing.T) {
	if n, err := ParseFocusLimit(nil); n != 0 || err != nil {
		t.Fatalf("unset: %d, %v", n, err)
	}

	if n, err := ParseFocusLimit(ptr("3")); n != 3 || err != nil {
		t.Fatalf("3: %d, %v", n, err)
	}

	if _, err := ParseFocusLimit(ptr("x")); err == nil {
		t.Fatal("broken value: want error")
	}
}

func ptr(s string) *string { return &s }
