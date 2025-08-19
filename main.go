package main

import "fmt"

func main() {
	fmt.Println(LargestPower(3))
}

func LargestPower(n uint64) int {
	k := 0
	power := uint64(1)

	for power*3 < n {
		power *= 3
		k++
	}
	return k
}
