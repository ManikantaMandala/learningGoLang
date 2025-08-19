package main

import (
	"errors"
	"fmt"
)

func main() {
	// var intNum int = 127
	// // fmt.Println(intNum + 1)

	// var floatNum float32 = 10.234
	// fmt.Println(floatNum)

	// var result = intNum + int(floatNum)
	// fmt.Println(int8(floatNum))
	// fmt.Println(intNum)
	// fmt.Println(result)

	// var intNum1 int = 3
	// var intNum2 int = 2

	// fmt.Println(intNum1 / intNum2)

	// var myName = "Manikanta Mandala"
	// var myString rune = 'a'
	// fmt.Println(myString)

	// var var1, var2 = 2, 2.5
	// myVar := foo()
	// fmt.Println(myVar)
	// myVar = "hello " + myName
	// fmt.Printf(myVar + "\n")
	// fmt.Printf("var1 type: %T. var2 type: %T", var1, var2)

	// const myConst string = "this is a cont value"
	// // myConst = "changing a const value throw a compile time error"
	// printValue := "Hello World"
	// printMe(printValue)

	// var result, remainder, err = intDivision(12, 3)

	// if err != nil {
	// 	fmt.Println("Error: ", err)
	// 	return
	// } else if remainder == 0 {
	// 	fmt.Printf("The division is done perfectly: %v", result)
	// } else {
	// 	fmt.Printf("Result: %v with a remainder %v", result, remainder)
	// }

	// switch {
	// case err != nil:
	// 	fmt.Println("Error: ", err)
	// case remainder == 0:
	// 	fmt.Printf("The division is done perfectly: %v \n", result)
	// default:
	// 	fmt.Printf("Result: %v with a remainder %v \n", result, remainder)
	// }

	// switch remainder {
	// case 0:
	// 	fmt.Printf("The division is done perfectly: %v \n", result)
	// default:
	// 	fmt.Printf("Result: %v with a remainder %v \n", result, remainder)
	// }

	learningArrays()
}

func printMe(printValue string) {
	fmt.Println(printValue)
}

func intDivision(numerator int, denominator int) (int, int, error) {
	if denominator == 0 {
		return 0, 0, errors.New("can't divide by zero")
	}
	return numerator / denominator, numerator % denominator, nil
}
