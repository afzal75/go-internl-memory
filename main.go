package main

import "fmt"

var (
	a=10
)

func add (x int, y int) {
	z:= x+y
	fmt.Println(z)
}

func main () {
	add(1,2)
	add(a,4)
}

func init () {
	fmt.Println("Hello World")
}



// * Code Segment --> Function
// * Data Segment --> Global Variable
// * Stack --> Function execution time এ তা  stack এ থাকে। 
// ***Stack Frame--> Stack এর ভিতরে প্রত্যেকটা ফাংশনের জন্য যে মেমরি Allocation হয়। 
// * Stack is Faster than Global Memory
// ***Gerbage Collector(GC) --> Controll heap




/* 2 phases for the Go Program running:
	1. compilation phase
	2. execution phase

	--> go run main.go => compile--> create a binary file named main--> then automatically execute the  binary file

	--> go build main.go => compile--> create a binary file named main --> then we can execute the binary file by running ./main

	--> Go is a compiled language, so it compiles the code before executing it.
	-->In the compilation phase, all the constants and functions are allocated in the code segment(read-only). And all the global variables are allocated in the data segment.
	--> In the execution phase, the stack is used for function execution and local variables.

*/