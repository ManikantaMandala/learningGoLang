package main

import "fmt"

func learningArrays() {
	// learning arrays
	// fixed length, same type, indexable, contiguous in memory

	var intArr [3]int32
	floatArr := [3]float32{2.3, 3.4, 4.5}

	intArr[0] = 23
	intArr[1] = 13
	intArr[2] = 17

	fmt.Println(intArr)
	fmt.Println(intArr[0])
	fmt.Println(intArr[1])
	fmt.Println(intArr[2])

	fmt.Println(floatArr[1:3])
}
