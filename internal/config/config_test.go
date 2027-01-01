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

	for _, v := range []string{"3", "0"} {
		if err := k.Validate(v); err != nil {
			t.Fatalf("%q: %v", v, err)
		}
	}

	for _, v := range []string{"-1", "abc", ""} {
		want := "invalid value for focus.limit: " + v + " (must be 0 or a positive integer)"

		if err := k.Validate(v); err == nil || err.Error() != want {
			t.Fatalf("%q: got %v", v, err)
		}
	}
}

func TestParseFocusLimit(t *testing.T) {
	if n, err := ParseFocusLimit(nil); n != 3 || err != nil {
		t.Fatalf("unset: %d, %v", n, err)
	}

	if n, err := ParseFocusLimit(ptr("3")); n != 3 || err != nil {
		t.Fatalf("3: %d, %v", n, err)
	}

	if n, err := ParseFocusLimit(ptr("0")); n != 0 || err != nil {
		t.Fatalf("0: %d, %v", n, err)
	}

	if _, err := ParseFocusLimit(ptr("x")); err == nil {
		t.Fatal("broken value: want error")
	}
}

func ptr(s string) *string { return &s }
