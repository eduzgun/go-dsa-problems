package array


// First try the hash set way - invalid because O(n) space complexity
func FindDuplicateHash(list []int) int {
	seen := make(map[int]bool)
	for _, num := range list {
		if seen[num] {
			return num
		}
		seen[num] = true
	}
	return -1
}

// Step 2
// Because all integers are positive, and are less than n
// We don't want to waste space, can we use the array itself to track numbers?
// Use the value to tell us which position to mark. OH, that's very smart
// We subtract 1 because array indices start at 0, but our numbers start at 1.
// In INTERVIEWS when you hear: "find duplicates", "O(1) space", "numbers in range 1..n or 0..n..1 we use same array as storage"

// [3,2,2,1,4]
// 1232
func FindDuplicate(list []int) int {
	for _, item := range list {
		itemIndex := abs(item) - 1
		if list[itemIndex] == -1 {
			return item
		}

		list[itemIndex] = -1
	}
	return -1
}

// Math function to return the absolute non negative value
func abs(a int) int {
	if a < 0 {
		return -1 * a
	}
	return a
}
