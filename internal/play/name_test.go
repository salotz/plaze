package play

import "testing"

func TestParseRef(t *testing.T) {
	cases := []struct {
		in      string
		ns      string
		name    string
		short   bool
		wantErr bool
	}{
		{in: "spellcheck", name: "spellcheck", short: true},
		{in: "salotz/spellcheck", ns: "salotz", name: "spellcheck"},
		{in: "salotz.spellcheck", ns: "salotz", name: "spellcheck"},
		{in: "plaze://salotz/spellcheck", ns: "salotz", name: "spellcheck"},
		{in: "'salotz/spellcheck'", ns: "salotz", name: "spellcheck"},
		{in: "zypper-dup-digest", name: "zypper-dup-digest", short: true},
		{in: "Salotz/spellcheck", wantErr: true},
		{in: "a/b/c", wantErr: true},
		{in: "a.b.c", wantErr: true},
		{in: "https://salotz/spellcheck", wantErr: true},
		{in: "", wantErr: true},
	}
	for _, tc := range cases {
		got, err := ParseRef(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("%q: expected error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if got.Namespace != tc.ns || got.Name != tc.name || got.IsShort() != tc.short {
			t.Fatalf("%q: got ns=%q name=%q short=%v", tc.in, got.Namespace, got.Name, got.IsShort())
		}
	}
}

func TestValidateToken(t *testing.T) {
	ok := []string{"salotz", "spellcheck", "zypper-dup-digest", "a", "gpt4"}
	for _, s := range ok {
		if err := ValidateToken(s); err != nil {
			t.Fatalf("%q: %v", s, err)
		}
	}
	bad := []string{"", "Spell", "foo_bar", "foo.name", "-x", "x-", "Foo-Bar"}
	for _, s := range bad {
		if err := ValidateToken(s); err == nil {
			t.Fatalf("%q: expected error", s)
		}
	}
}
