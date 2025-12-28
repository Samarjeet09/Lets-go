package main

import "fmt"

func main() {
	var intNum int = 4
	fmt.Println(intNum)
	// uints, floats,float64

	var floatNum32 float32 = 10.1
	var intNum32 int32 = 2

	var result float32 = floatNum32 + float32(intNum32)
	fmt.Println(result)

	// strings and runes lol
	// string can be defined using "" or ``
	var myRune rune = 'a'
	fmt.Println(myRune)

	// various ways to define vars
	var doesntNeedType = "if var is defined inline"
	fmt.Println(doesntNeedType)

	doestNeedVar := "if we use this syntax"

	fmt.Println(doestNeedVar)

	// constants defined using const

}
