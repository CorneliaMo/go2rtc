package cs2

import (
	"bytes"
	"testing"
)

func TestP2PIDPrefixWidth(t *testing.T) {
	for _, prefix := range []string{"ABC", "ABCDEF", "XMSYCNT"} {
		got, err := buildP2PIDBlock(prefix + "-123456-GHIJK")
		if err != nil {
			t.Fatal(err)
		}
		want := []byte{
			0, 0, 0, 0, 0, 0, 0, 0,
			0, 1, 0xe2, 0x40,
			'G', 'H', 'I', 'J', 'K', 0, 0, 0,
		}
		copy(want, prefix)
		if !bytes.Equal(got, want) {
			t.Errorf("%s: got %x, want %x", prefix, got, want)
		}
	}
	if _, err := buildP2PIDBlock("ABCDEFGH-123456-GHIJK"); err == nil {
		t.Error("accepted an eight-byte prefix")
	}
}
