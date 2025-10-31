package threesum

import (
	"reflect"
	"sort"
	"testing"
)

func TestThreeSum(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{
			name: "basic example",
			nums: []int{-1, 0, 1, 2, -1, -4},
			want: [][]int{
				{-1, -1, 2},
				{-1, 0, 1},
			},
		},
		{
			name: "no triplets",
			nums: []int{1, 2, -2, -1},
			want: nil,
		},
		{
			name: "includes duplicates",
			nums: []int{0, 0, 0, 0},
			want: [][]int{
				{0, 0, 0},
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := ThreeSum(tc.nums)
			if !sameTriplets(got, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}

func sameTriplets(a, b [][]int) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	if len(a) != len(b) {
		return false
	}

	normalize := func(triplets [][]int) {
		for _, triplet := range triplets {
			sort.Ints(triplet)
		}
		sort.Slice(triplets, func(i, j int) bool {
			for k := 0; k < len(triplets[i]); k++ {
				if triplets[i][k] != triplets[j][k] {
					return triplets[i][k] < triplets[j][k]
				}
			}
			return false
		})
	}

	copyA := make([][]int, len(a))
	for i := range a {
		copyA[i] = append([]int(nil), a[i]...)
	}
	copyB := make([][]int, len(b))
	for i := range b {
		copyB[i] = append([]int(nil), b[i]...)
	}

	normalize(copyA)
	normalize(copyB)

	return reflect.DeepEqual(copyA, copyB)
}
