package threesum

// ThreeSum should return all unique triplets whose values sum to zero.
// A standard approach is sorting the input and sweeping with two pointers.
func ThreeSum(nums []int) [][]int {
	var store [][]int
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			for k := j + 1; k < len(nums); k++ {
				if i < j && j < k {
					if nums[i]+nums[j]+nums[k] == 0 {
						store = append(store, []int{nums[i], nums[j], nums[k]})
					}
				}
			}
		}
	}
	return store
}
