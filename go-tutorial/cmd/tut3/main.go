package main

import (
	"errors"
	"fmt"
)

func main() {
	var printValue string = "hello"
	printMe(printValue)
	var numerator int = 32
	var denominator int = 2

	var result, remainder int = intDivision(numerator, denominator)
	// fmt.Println(result)
	fmt.Printf("The res is %v and rem is %v", result, remainder)

	// say if our input for denominator is 0
	denominator = 0
	var result2, remainder2, err = intDivisionErrorHandled(numerator, denominator)

	if err != nil {
		fmt.Println("hihihi")
		fmt.Printf(err.Error())
	} else if remainder2 == 0 {
		fmt.Printf("The res is %v", result2)
	} else {
		fmt.Printf("The res is %v and rem is %v", result2, remainder2)

	}

}

func printMe(printValue string) {
	fmt.Println(printValue)
}

func intDivision(numerator int, denominator int) (int, int) {
	var result int = numerator / denominator
	var remainder int = numerator % denominator
	return result, remainder
}

// if our func can encounter errors we also return it
func intDivisionErrorHandled(numerator int, denominator int) (int, int, error) {
	var err error
	if denominator == 0 {
		err = errors.New("Cannot divide by zero")
		return 0, 0, err

	}
	var result int = numerator / denominator
	var remainder int = numerator % denominator
	return result, remainder, err
}
