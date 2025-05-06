package main

import (
	"fmt"
	"os"
)

func main() {
	l := NewLox()

	switch len(os.Args) {
	case 1:
		if err := l.RunREPL(); err != nil {
			fmt.Println(err)
		}
	case 2:
		if err := l.RunFile(os.Args[1]); err != nil {
			fmt.Println(err)
		}

	default:
		fmt.Println("Usage: glox [path to lox script]")
	}
}
