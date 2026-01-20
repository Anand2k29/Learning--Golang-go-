package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "welcome to user input " // storing inside a variable
	fmt.Println(welcome)                // Calling the variable and printing the output

	// bufio --> { Buffered input/output}
	/*Why use it ?
	Instead of reading input one character at a time (which is slow),
	bufio reads a large chunk (a "buffer") of data at once. It is very useful
	when you want to read full sentences or lines of text that include spaces.
	*/

	/* os.Stdin (Standard Input) -- represents -- Standard Input stream.
	This usually points to your keyboard. When you type
	into the terminal, that data goes into os.Stdin.
	*/

	// NewReader -- specific Function inside bufio
	//t takes an input source (like os.Stdin) and wraps it in a "buffer" so you can read from it efficiently.

	reader := bufio.NewReader(os.Stdin)
	//This line creates a new "Reader" tool and saves it in a variable named reader
	fmt.Println("Enter the rating for our pizza: ")

	// COMMA OK  || ERROR OK
	//input, _ := ... means "Save the text into input, but throw away
	//  the error because I don't care about it right now."
	input, _ := reader.ReadString('\n')
	//Whatever you typed (plus the Enter key press) is saved into the variable named input.
	fmt.Println("Thanks for rating, ", input)
	fmt.Printf("Type of the rating : %T", input)

}
