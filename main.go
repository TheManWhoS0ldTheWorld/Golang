package main

import (
	"fmt"
	"math"
)

func main() {
	height, weight := 1.90, 100
	imt := float64(weight) / math.Pow(height, 2)
	fmt.Println(imt)

}
