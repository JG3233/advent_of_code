package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		program string
		want    int
		wantErr bool
	}{
		{"obbvb", 16, false},
		{"roygbv", 11, false},
		{"vbgyor", 30, false},
		{"vvvvvv", 35, false},
		{"roxgb", 0, true},
	}
	for _, test := range tests {
		program := []byte(test.program)
		got, err := part1(program)
		if err != nil && !test.wantErr {
			t.Errorf("part1(%q) unexpected error: %v", test.program, err)
			continue
		}
		if err == nil && test.wantErr {
			t.Errorf("part1(%q) expected an error, got nil", test.program)
			continue
		}
		if test.wantErr {
			continue
		}
		if got != test.want {
			t.Errorf("part1(%q) = %d, want %d", test.program, got, test.want)
		}
	}
}
