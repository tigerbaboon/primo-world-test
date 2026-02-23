package main

func Merge(collection1, collection2, collection3 []int) []int {
	len1, len2, len3 := len(collection1), len(collection2), len(collection3)
	totalLen := len1 + len2 + len3
	result := make([]int, 0, totalLen)

	idx1 := len1 - 1
	idx2 := 0
	idx3 := 0

	for idx1 >= 0 || idx2 < len2 || idx3 < len3 {
		var val1, val2, val3 int
		has1 := idx1 >= 0
		has2 := idx2 < len2
		has3 := idx3 < len3

		if has1 {
			val1 = collection1[idx1]
		}
		if has2 {
			val2 = collection2[idx2]
		}
		if has3 {
			val3 = collection3[idx3]
		}

		if has1 && (!has2 || val1 <= val2) && (!has3 || val1 <= val3) {
			result = append(result, val1)
			idx1--
		} else if has2 && (!has3 || val2 <= val3) {
			result = append(result, val2)
			idx2++
		} else {
			result = append(result, val3)
			idx3++
		}
	}

	return result
}
