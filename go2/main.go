package main

import "fmt"

func main() {

	var word string
	var sum int

	fmt.Println("Please enter a word")
	fmt.Scan(&word)

	count := []byte(word)
	for _, someByte := range count {

		sum += int(someByte)

	}

	fmt.Println("The sum of unicode values of the word", word, "is", sum)

}
