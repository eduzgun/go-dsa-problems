package array

import (
	"sort"
)

// []int{1, 2, -4, 6, 3}
// sort -> []int{-4, 1, 2, 3, 6}
// add 0 -> []int{-4, 0, 1, 2, 3, 6}
func ZeroSumTriplets(list []int) [][]int {
	// Do we need a sliding window? Nah two pointers only
	answer := make([][]int, 0)

	// First sort
	sort.Ints(list)

	for i, x := range list {
		left := i + 1
		right := len(list) - 1
		target := (0 - x)

		// How to skip duplicates????
		// skip duplicate4s in outer loop
		// check i > 0 to not cause index out of range error
		if i > 0 && list[i] == list[i-1] {
			continue
		}
		for left < right {
			total := list[left] + list[right]

			if total == target {
				answer = append(answer, []int{x, list[left], list[right]})

				// Skip all duplicates for left
				for left < right && list[left] == list[left+1] {
					left++
				}

				// Skip all duplicates for right
				for left < right && list[right] == list[right-1] {
					right--
				}

				// Now move to next distinct values
				left++
				right--

			} else if total < target {
				left++
			} else if total > target {
				right--
			}
		}
	}

	return answer
}
