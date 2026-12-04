package datatype

import "testing"

func TestClampIconScale(t *testing.T) {
	cases := []struct {
		in   int
		want int
	}{
		{-50, -20},
		{-20, -20},
		{-5, -5},
		{0, 0},
		{7, 7},
		{20, 20},
		{99, 20},
	}
	for _, tc := range cases {
		if got := ClampIconScale(tc.in); got != tc.want {
			t.Fatalf("ClampIconScale(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}

	info := ItemIconIconInfo{ItemType: 2, Src: "/uploads/a.png", Scale: 42}
	info.Normalize()
	if info.Scale != 20 {
		t.Fatalf("Normalize scale = %d, want 20", info.Scale)
	}
}
