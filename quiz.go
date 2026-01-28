package main

import "fmt"

func main() {

	fmt.Println("Hi welcome to Lucciano's quiz game")
	fmt.Printf("Enter your name: ")
	var name string
	fmt.Scan(&name)
	fmt.Printf("Hello, %v welcome to the game!\n", name)

	fmt.Printf("Enter your age: ")
	var age uint
	fmt.Scan(&age)

	if age >= 10 {
		fmt.Println("Yay you can play the game!")
	} else {
		fmt.Println("Sorry you can't play the game!")
		return
	}
	score := 0
	num_questions := 2
	fmt.Printf("What is better, RTX 3038 or RTX 3037? ")
	var answer string
	var answer1 string
	fmt.Scan(&answer, &answer1)
	if answer+" "+answer1 == "RTX 3038" || answer+" "+answer1 == "rtx 3038" {
		fmt.Println("Correct!")
		score += 1

	} else {
		fmt.Println("Incorrect!")
	}

	fmt.Printf("How many cores does the Ryzen 9 3900x have? ")
	var cores int
	fmt.Scan(&cores)

	if cores == 12 {
		fmt.Println("Correct!")
		score += 1
	} else {
		fmt.Println("Incorrect!")
	}
	fmt.Printf("You scored %v, out of %v questions\n", score, num_questions)
	percent := (float64(score) / float64(num_questions)) * 100
	fmt.Printf("You scored %v%% ", percent)
}
