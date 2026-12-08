package jurisdiction

import (
	"bytes"
	"testing"
)

func TestGetBorders(t *testing.T) {
	data, err := GetBorders()
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 2 || data[0] < 'A' || data[0] > 'Z' || data[1] < 'A' || data[1] > 'Z' {
		t.Fatalf("borders must start with a country code, got %q", data[:min(len(data), 2)])
	}
	want := bytes.Clone(data)
	data[0] ^= 0xff
	again, err := GetBorders()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, want) {
		t.Fatal("each call must return independent bytes")
	}
}
