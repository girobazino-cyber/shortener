package main

import "fmt"

func main() {
	var a any = "пёс"
	n, ok := a.(int)
	
	fmt.Println(n, ok)
}
