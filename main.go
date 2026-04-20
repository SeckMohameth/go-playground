package main

import "fmt"

// declared at the package level, outside of any function, is called a "package-level variable"
var homeTown string = "West Haven"

func main() {
	fmt.Println("Go is running!")
	fmt.Println("Home town:", homeTown)

	// Values and variables

	name := "Mohameth" // short declaration
	age := 29

	fmt.Println(name, age)

	fmt.Println("Hello, " + name)
	fmt.Println(1 + 1)     // 2
	fmt.Println("1" + "1") // 11

	fmt.Println(true && false) // false
	fmt.Print(true || false)   // true

	//
	var num1, num2 int = 1, 2
	var noValue int

	fmt.Println(num1, num2, noValue)

	num1 = 10 // reassigning a new value to num1. Don't need := because num1 is already declared
	fmt.Println(num1, num2, noValue)

	// can't change
	const pi = 3.14 // constant value that cannot be changed
	fmt.Println(pi)

	learnForLoops()

}
