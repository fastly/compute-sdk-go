package prim

import "testing"

func TestWstringString(t *testing.T) {
	for _, s := range []string{"", "a", "hello, world"} {
		w := NewReadBufferFromString(s).Wstring()
		if got := w.String(); got != s {
			t.Errorf("Wstring.String() = %q, want %q", got, s)
		}
	}
}
