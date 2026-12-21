package main

import (
	"log"
	"os"
)

func read_input_file() string {
	args := os.Args[1:]
	file_path := args[0]

	input_data, err := os.ReadFile(file_path)
	if err != nil {
		log.Panicln(err)
	}

	return string(input_data)
}

func main() {
	input_data := read_input_file()
}
