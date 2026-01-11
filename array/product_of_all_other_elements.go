package array

import "fmt"

func ProductOfAllOtherElements(list []int) []int {
	if len(list) == 0 {
		return list
	}

	n := len(list)
	left := make([]int, len(list))

	leftProduct := 1
	// build the left products first
	for i := range list {
		left[i] = leftProduct
		leftProduct *= list[i]
	}

	// Loop through list again and multiply left with right
	rightProduct := 1
	for i := n - 1; i >= 0; i-- {
		left[i] = left[i] * rightProduct
		rightProduct = rightProduct * list[i]

	}

	return left

}

func ProductOfAllOtherElementsFirstSolution(list []int) []int {
	if len(list) == 0 {
		return list
	}

	right := make([]int, len(list))
	left := make([]int, len(list))

	leftProduct := 1
	for i := 0; i < len(list); i++ {
		left[i] = leftProduct
		leftProduct *= list[i]
	}

	rightProduct := 1
	for i := len(list) - 1; i >= 0; i-- {
		right[i] = rightProduct
		rightProduct *= list[i]

	}

	fmt.Println("This left and right", left, right)

	for i := range len(list) {
		left[i] *= right[i]
	}

	return left

}
