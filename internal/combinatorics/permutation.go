package combinatorics

func GeneratePermutations[T any](items []T, k int) [][]T {
	var result [][]T
	current := make([]T, k)

	var backtrack func(depth int)
	backtrack = func(depth int) {
		if depth == k {
			// Make a copy of current before appending
			comb := make([]T, k)
			copy(comb, current)
			result = append(result, comb)
			return
		}

		for _, item := range items {
			current[depth] = item
			backtrack(depth + 1)
		}
	}

	if len(items) > 0 && k > 0 {
		backtrack(0)
	}
	return result
}
