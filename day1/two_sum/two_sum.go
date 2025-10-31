package twosum

// TwoSum should return indices of the two numbers such that they add up to target.
// Implement the classic hash-map approach or any other O(n) solution you prefer.
func TwoSum(nums []int, target int) []int {
	store := make(map[int]int)

	for i, val := range nums {
		key := target - val

		if j, ok := store[key]; ok {
			return []int{j, i}
		}

		store[val] = i
	}

	return []int{}
}
