func permute(nums []int) [][]int {
	var result [][]int
	var backtrack func(currentPath []int)

	// Helper function to check if a number is already in the current path
	contains := func(slice []int, val int) bool {
		for _, item := range slice {
			if item == val {
				return true
			}
		}
		return false
	}

	backtrack = func(currentPath []int) {
		// Base case: if the current permutation is complete, save a copy
		if len(currentPath) == len(nums) {
			pathCopy := make([]int, len(currentPath))
			copy(pathCopy, currentPath)
			result = append(result, pathCopy)
			return
		}

		// Explore all choices
		for _, num := range nums {
			// Skip numbers already used in the current path
			if contains(currentPath, num) {
				continue
			}

			// Make a choice
			currentPath = append(currentPath, num)

			// Recurse to build the rest of the permutation
			backtrack(currentPath)

			// Undo the choice (backtrack) to try the next number
			currentPath = currentPath[:len(currentPath)-1]
		}
	}

	backtrack([]int{})
	return result
}
