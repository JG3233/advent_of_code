package main

import (
	"strings"
	"testing"
)

func TestCountBarcode(t *testing.T) {
	tests := []struct {
		barcode string
		want    int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}
	for _, test := range tests {
		got := countBarcode(test.barcode)
		if got != test.want {
			t.Errorf("countBarcode(%q) = %d, want %d", test.barcode, got, test.want)
		}
	}
}

func TestSumBarcodes(t *testing.T) {
	lines := []string{"rgbrgbrgbr", "?rv", "o??v???y", "??bg?v??", "??b?????", "???"}
	got := sumBarcodes(lines)
	want := 16
	if got != want {
		t.Errorf("sumBarcodes(example) = %d, want %d", got, want)
	}
}

func TestBigBarcode(t *testing.T) {
	lines := []string{
		"rro??",
		"?g",
		"?g???",
		"??r?????",
		"??g?",
		"??",
		"yy?v?o",
		"???v",
		"b?g??",
		"?y??v?or",
		"????r?o",
		"??",
		"?????",
		"?r??v?r",
	}
	got := countBarcode(strings.Join(lines, ""))
	want := 16
	if got != want {
		t.Errorf("countBarcode(joined example) = %d, want %d", got, want)
	}
}
