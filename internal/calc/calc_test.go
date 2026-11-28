package calc

import (
	"math"
	"testing"
)

func TestEvaluate(t *testing.T) {
	cases := map[string]float64{"2+3*4": 14, "(2+3)*4": 20, "-2^2": -4, "2^3^2": 512, "10%4": 2, "1.5*2": 3, "8/4/2": 1}
	for in, want := range cases {
		got, err := Evaluate(in)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if math.Abs(got-want) > 1e-9 {
			t.Fatalf("%s: got %v want %v", in, got, want)
		}
	}
}
func TestInvalid(t *testing.T) {
	for _, in := range []string{"", "1/0", "(1+2", "1+*2", "1e309", "1/ (2-2)"} {
		if _, err := Evaluate(in); err == nil {
			t.Fatalf("expected %q to fail", in)
		}
	}
}
