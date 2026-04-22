package main

import (
	"bufio"
	"fmt"
	"os"
)

func simple_input() {
	var name string = "Dharak"
	fmt.Println("Enter name to update : ")
	fmt.Scanln(&name)

	fmt.Println("Name updated : ", name)
}

func buff_input() {

	var name string = "Dharak"
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter name to update : ")
	line, isPrefix, err := reader.ReadLine()
	fmt.Println(string(line), isPrefix, err)

	name = string(line)
	fmt.Println("Name updated : ", name)
}


func main() {
	var arr [5]int

	for i := 0; i < len(arr); i++ {
		arr[i] = i
	}

	fmt.Println(arr)
	
}
