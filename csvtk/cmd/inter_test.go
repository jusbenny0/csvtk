package cmd

import (
	"reflect"
	"testing"
)

// TestInterOutputOrder checks that shared keys are written in the order in
// which they first appear in the first file.
func TestInterOutputOrder(t *testing.T) {
	a := writeAccuracyInput(t, "a.csv", "id,n\nm,1\nc,1\nK,1\na,1\nx,1\nh,1\nc,2\nB,1\nz,1\nk,2\ne,1\nd,1\nj,1\nb,2\nf,1\nm,2\n")
	b := writeAccuracyInput(t, "b.csv", "id,n\na,1\nb,1\nc,1\nd,1\ne,1\nf,1\nh,1\nj,1\nk,1\nm,1\nz,1\nq,1\n")
	c := writeAccuracyInput(t, "c.csv", "id,n\nz,1\nm,1\nk,1\nj,1\nh,1\nf,1\ne,1\nd,1\nb,1\na,1\nx,1\n")
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"two files", []string{a, b}, []string{"m", "c", "a", "h", "z", "k", "e", "d", "j", "b", "f"}},
		{"three files", []string{a, b, c}, []string{"m", "a", "h", "z", "k", "e", "d", "j", "b", "f"}},
		// The last spelling in the first file is written at the position of the first one.
		{"ignore case", []string{"-i", a, b, c}, []string{"m", "k", "a", "h", "b", "z", "e", "d", "j", "f"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := [][]string{{"id"}}
			for _, key := range tc.want {
				want = append(want, []string{key})
			}
			out, _ := runAccuracyCLI(t, append([]string{"inter"}, tc.args...)...)
			if got := parseAccuracyCSV(t, out); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}
