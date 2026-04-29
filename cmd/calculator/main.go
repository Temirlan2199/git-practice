package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/Temirlan2199/git-practice/internal/calculator"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Println("Usage: go run ./cmd/calculator <add|sub|mul|div> <a> <b>")
		os.Exit(1)
	}

	operation := os.Args[1]

	a, err := strconv.ParseFloat(os.Args[2], 64)
	if err != nil {
		fmt.Println("Invalid first number:", err)
		os.Exit(1)
	}

	b, err := strconv.ParseFloat(os.Args[3], 64)
	if err != nil {
		fmt.Println("Invalid second number:", err)
		os.Exit(1)
	}

	var result float64

	switch operation {
	case "add":
		result = calculator.Add(a, b)
	case "sub":
		result = calculator.Subtract(a, b)
	case "mul":
		result = calculator.Multiply(a, b)
	case "div":
		result, err = calculator.Divide(a, b)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	default:
		fmt.Println("Unknown operation:", operation)
		os.Exit(1)
	}

	fmt.Println(result)
}
