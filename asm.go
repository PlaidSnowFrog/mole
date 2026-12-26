package main

import "strconv"

func ParseToAsm(input []Node) string {
	var output string

	for i, n := range input {
		switch node := n.(type) {
		case *Function:
			if node.Name == "main" {
				output += ".global _main\n_main:\n"
			}
		case *Return:
			output += "  mov x8, #93\n  mov x0, #"
			switch val := node.Value.(type) {
			case *IntLiteral:
				output += strconv.Itoa(val.Value)
			case *StringLiteral:
				output += val.Value
			}
			output += "\n"
		}
	}

	return output
}
