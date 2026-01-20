package main

import "fmt" //called automatically when the we define it ( eg-> fmt )

func main() {
	// definiing a variable
	var username string = "Anand"
	fmt.Println(username) // for output
	// %T --> to check the type
	fmt.Printf("Variable is of type : %T \n ", username)

	// go mod init <Module name > ---> Creates a go.mod file
	// module: Defines the module's identity. This is how other projects will import your code.

	var isLoggedIn bool = false
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is of type : %T \n", isLoggedIn)

	var smallVal uint8 = 255 // several types of units are present --> each unit has specific range { like unit8 is from 0 - 255}
	fmt.Println(smallVal)
	fmt.Printf("Variable is of type: %T \n", smallVal)

	var smallFloat float64 = 255.703750375 // float32 & float64 --> types of flaot ... they can store more value according to their no. after deciaml ....
	fmt.Println(smallFloat)
	fmt.Printf("Variable is of type: %T \n", smallFloat)

	// Default values and some Aliases
	// Better thing obt GOLOANG is that it does not create any garbage value
	// It gives 0 Instead
	var anotherVariable int
	fmt.Println(anotherVariable)
	fmt.Printf("Variable is of type: %T \n", anotherVariable)

	//Implicit type
	// if you don't declare the variable type
	// Lexer will automatically declare its type depending upon the arguments
	var website = " yoyo.in"
	fmt.Println(website)

	// no var style
	// := -> Short Variable Declaration Operator.
	/* WHat it does
		"Create a variable with this name, look at the value on the right, figure out what type it is (int, string, float, etc.), and assign it."
	It serves three purposes at once:
	1.Declaration: Creates the variable.
	2.Assignment: Gives it a value.
	3.Type Inference: Automatically detects the type (no need to write int or string).
	*/

	// := --> only can be used in a method but not in outside or global
	numberOfUser := 3000
	fmt.Println(numberOfUser)

}
