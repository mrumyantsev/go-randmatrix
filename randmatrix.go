package randmatrix

import "math/rand"

type empty struct{}

// RandMatrix generates 2D matrices, filled with unique random numbers.
//
// It takes x and y parameters as the dimesions of an output matrix,
// and it takes min and max parameters to specify minimal and maximal
// numbers that the matrix will be fill of.
//
// Returns [][]int64 representation of a matrix.
//
// The function will return nil if the whole number range specified by
// min and max parameters is less than total number count in a matrix,
// and if any of x and y dimensional parameters is less or equal to zero.
func RandMatrix(x, y, min, max int) [][]int64 {

	// Checking parameters.

	if x <= 0 || y <= 0 {
		return nil
	}

	if min > 0 {
		min = 0
	}

	if max < 0 {
		max = 0
	}

	total := x * y
	numRange := int64(min*-1 + max + 1)

	if numRange < int64(total) {
		return nil
	}

	// Creating of a map and filling it with unique random numbers.

	unique := make(map[int64]empty, total)
	count, oldCount := 0, 0
	var random int64

	for count < total {
		random = rand.Int63n(numRange) + int64(min)
		unique[random] = empty{}
		count = len(unique)

		if count == oldCount {
			continue
		}

		oldCount = count
	}

	// Creating of a 2D slice for the output matrix and filling it with
	// the numbers from the map.

	rmat := make([][]int64, y)

	for j := 0; j < y; j++ {
		rmat[j] = make([]int64, x)
	}

	i, j := 0, 0

	for number := range unique {
		rmat[j][i] = number

		i++

		if i == x {
			i = 0
			j++
		}
	}

	return rmat
}
