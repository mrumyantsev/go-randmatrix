package randmatrix_test

import (
	"fmt"
	"testing"

	"github.com/mrumyantsev/go-randmatrix"
	"github.com/mrumyantsev/go-randmatrix/lib"
)

func TestRandMatrix(_ *testing.T) {
	tests := []struct {
		x, y, min, max int
		isMustShow     bool
	}{
		// must show nothing
		{3, 0, -1, 1, false},
		{0, 3, -1, 1, false},
		{2, 2, -1, 1, false},
		{3, 3, -4, 3, false},

		// must show matrices
		{1, 3, -1, 1, true},
		{3, 1, -1, 1, true},
		{3, 3, -4, 4, true},
		{5, 1, 0, 1_000_000, true},
		{3, 6, -1_000_000, 0, true},
	}

	var rmat [][]int64

	for _, test := range tests {
		rmat = randmatrix.RandMatrix(test.x, test.y, test.min, test.max)

		fmt.Printf(
			"matrix %dx%d, min_val = %d, max_val = %d\n",
			test.x, test.y, test.min, test.max,
		) // matrix caption

		if !test.isMustShow {
			fmt.Println("-") // no show placeholder
		}

		lib.PrintRandMatrix(rmat) // printing matrix

		fmt.Println() // bottom offset
	}
}
