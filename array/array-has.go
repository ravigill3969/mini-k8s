package array

func Has(n int, arr []int) bool {
	for i := range arr {
		if arr[i] == n {
			return true
		}
	}

	return false
}
