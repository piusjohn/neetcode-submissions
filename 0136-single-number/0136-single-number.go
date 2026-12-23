func singleNumber(nums []int) int {
	seen := make(map[int]bool)
	duplicates := make(map[int]bool)

	for _, num := range nums {
		if seen[num] {
			duplicates[num] = true
		} else {
			seen[num] = true
		}
	}

	for num := range seen {
		if !duplicates[num] {
			return num
		}
	}

	return 0
}
