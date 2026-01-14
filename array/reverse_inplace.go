package array

func ReverseInPlace(list []int, start, end int) []int {
	for start < end {
		list[start], list[end] = list[end], list[start]
		start++
		end--
	}
	return list
}
