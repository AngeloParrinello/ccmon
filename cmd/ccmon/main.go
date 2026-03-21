package main

import (
	"fmt"
	"log"

	"github.com/AngeloParrinello/ccmon/internal/discovery"
)

func main() {
	fmt.Println("Hello, ccmon!")
	files, err := discovery.FindJSONLFiles()
	if err != nil {
		log.Fatal(err)
	}
	for _, file := range files {
		fmt.Println(file)
	}
}
