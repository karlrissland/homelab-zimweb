package server

import (
	"encoding/base64"
	"testing"
)

func TestCursorBoundsAndInstance(t *testing.T) {
	generation := "00000000000000000000000000000001"
	value := encodeCursor(generation, 50)
	start, err := decodeCursor(value, generation, 0, 100)
	if err != nil || start != 50 {
		t.Fatalf("valid cursor rejected: %v", err)
	}
	if _, err := decodeCursor(value, "00000000000000000000000000000002", 0, 100); err == nil || err.(*cursorError).Status != 409 {
		t.Fatal("stale cursor accepted")
	}
	for _, value := range []string{"invalid!!", encodeCursor(generation, 101),
		base64.RawURLEncoding.EncodeToString([]byte(`{"version":1,"generation":"` + generation + `","next":4294967296}`))} {
		if _, err := decodeCursor(value, generation, 0, 100); err == nil || err.(*cursorError).Status != 400 {
			t.Fatal("malformed/out-of-range cursor accepted")
		}
	}
}
