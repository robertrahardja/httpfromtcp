package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	f, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err.Error())
	}
	fmt.Printf("the file : {}", f)
}
