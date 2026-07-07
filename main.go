package main

import (
	"ascii-art/generate"
	"fmt"
	"os"
)

func main() {
	//checking lenght of the arguments
	args := os.Args[1:]
	if len(args) < 1 || len(args) > 2 {
		fmt.Println("Error: Invalid number of Arguments")
		return
	}

	bannerFile := "standard.txt"
	if len(args) == 2 {
		bannerFile = args[1] + ".txt"
	}
	//Generating the ascii art
	if err := generate.GenerateASCIIArt(args[0], bannerFile); err != nil {
		fmt.Println(err)
	}
}
