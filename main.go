package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

func Read_input_file() string {
	args := os.Args[1:]
	file_path := args[0]

	input_data, err := os.ReadFile(file_path)
	if err != nil {
		log.Panicln(err)
	}

	return string(input_data)
}

func printNode(n Node, indent string) {
	switch node := n.(type) {
	case *Function:
		fmt.Printf("%sFunction %s\n", indent, node.Name)
		for _, stmt := range node.Body {
			printNode(stmt, indent+"  ")
		}
	case *Return:
		fmt.Printf("%sReturn\n", indent)
		printNode(node.Value, indent+"  ")
	case *IntLiteral:
		fmt.Printf("%sInt %d\n", indent, node.Value)
	case *StringLiteral:
		fmt.Printf("%sString %q\n", indent, node.Value)
	}
}

func main() {
	input_data := Read_input_file()
	tokens := Tokenize(input_data)
	parser := NewParser(tokens)
	program := parser.ParseProgram()
	for _, node := range program {
		printNode(node, "")
	}
	_ = strconv.Itoa
}
