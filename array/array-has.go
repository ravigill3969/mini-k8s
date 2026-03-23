package array

import "fmt"

func Has(n int, arr []int) bool {
	for i := range arr {
			fmt.Println(arr[i])
		if arr[i] == n {
			return true
		}
	}

	return false
}
