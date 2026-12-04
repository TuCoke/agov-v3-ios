package displayid

import "testing"

func TestFirst(t *testing.T) {
	for _, tc := range []struct {
		ids  []int
		want int
	}{{nil, 0}, {[]int{0}, 0}, {[]int{17}, 17}, {[]int{4, 9}, 4}, {[]int{-1}, -1}} {
		if got := First(tc.ids); got != tc.want {
			t.Errorf("First(%v)=%d; want %d", tc.ids, got, tc.want)
		}
	}
}
