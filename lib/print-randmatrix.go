package lib

import "fmt"

// PrintRandMatrix prints the generated 2D matrix of [][]int64 type.
//
// The function will not print anything if given nil or matrix with any
// of x or y dimensional sizes that equals to zero.
func PrintRandMatrix(rmat [][]int64) {
	if len(rmat) == 0 {
		return
	}

	if len(rmat[0]) == 0 {
		return
	}

	y := len(rmat)
	x := len(rmat[0])

	for j := 0; j < y; j++ {
		for i := 0; i < x; i++ {
			fmt.Printf("%d\t", rmat[j][i])
		}

		fmt.Println()
	}
}
