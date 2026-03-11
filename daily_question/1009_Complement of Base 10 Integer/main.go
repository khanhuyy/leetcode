package main

import "fmt"

func bitwiseComplement(n int) int {
	if n == 0 {
		return 1
	}

	mask := 0
	tmp := n

	for tmp > 0 {
		mask = (mask << 1) | 1
		tmp >>= 1
	}

	return n ^ mask
}

func main() {
	fmt.Println(bitwiseComplement(7))
}
