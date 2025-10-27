package main

import "fmt"

var count int = 1

func main() {
	name := "Sazid"
	salary := 13.5
	married := false

	fmt.Println("Hi, ", name, " You are getting ", salary, " in Microland. And you are ", married)

	displayAnother()
}

func displayAnother() {
	firstName := "Sproothi"

	fmt.Println(firstName)
}
