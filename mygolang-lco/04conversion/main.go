package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to our pizza app ")
	fmt.Println("Plz rate our pizza between 1 & 5")

	reader := bufio.NewReader(os.Stdin) // for input

	input, _ := reader.ReadString('\n')

	fmt.Println("Thanks for rating,", input)

	// If you want to add 1 to the rating that user has given

	// numRating = input + 1 --> can't be done like this
	/* bcoz u have already defined input as string and here u r
	passing a integer which will give you error
	*/

	//1. ParseFloat() -> ParseFloat(s string, bitSize int)
	numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	// but using this line will give an error -> { code before} [numRating, err := strconv.ParseFloat(input, 64)]
	// cut the input out form the previous code
	// strconv.ParseFloat: parsing "4\n": invalid syntax

	if err != nil { // if error is not equal to nil
		fmt.Println(err)
	} else {
		fmt.Println("Added to 1 to rating: ", numRating+1)
	}
}
