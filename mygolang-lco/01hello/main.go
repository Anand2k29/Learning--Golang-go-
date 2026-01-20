// always open main file by
// click main file -> open in integrated terminal

package main

//fmt-- format
import "fmt" // in go u don't need to import packages they will be imported automatically

// go <command> [arguments] --> syntax in terminal don't use brackets
// go run main.go --> to run the pgm
// go help -->> for the help , it will open the req. documentation in the terminal

func main() {
	//fmt.Println(" ") --> for output
	//fp + tab --> shortcut
	fmt.Println("Hello from Anand ")
}

// go does not ask for SEMI-COLONS ......
// LEXER handles this part
// lexer --> found in almost every programming language ( different op's for every pgm language)
// lexer --> the main work of lexer is to check the grammer of the language & syntax & also checks if you r following the rules or not

/* Types in Golang
1. Case senisitive ; almost
2. Variable type should be known in advance
2. Everything is a type
TYPE - eg --> {String , Bool, Integer( signed & unsigned ), Floating , Complex }

Advanced type --> {Array, Slices, Maps, Structs, Pointers}
*/
