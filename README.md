# go-randmatrix

This library is made for generating 2D matrices, filled with unique random numbers.

### Features

1. Matrices has `x` and `y` customized dimension parameters.
2. Numbers in matrix are limited by `min` and `max` parameters.
3. All the numbers in output matrix are unique.
4. (Optional) The library does have simple printing function for displaying matrices.

## System Requirements

- Windows/Linux/macOS.
- Go v1.15 or higher.

## Usage

1. Generate a 2D matrix with dimension of 2x3, the lowest number of -100 and the highest number of 50.

``` go
import "github.com/mrumyantsev/go-randmatrix"

func foo() {
    rmat := randmatrix.RandMatrix(2, 3, -100, 50)
}
```

2. Print the generated matrix.

``` go
import "github.com/mrumyantsev/go-randmatrix/lib"

func bar(rmat [][]int64) {
    lib.PrintRandMatrix(rmat)
}
```

## Testing

1. Enter the command below to test this library.

``` bash
go test
```
