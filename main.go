package main

import (
	"fmt"
	"os"
)

func main() {
	args := GetArgs()
	if len(args) == 0 {
		fmt.Println("sizu golang tools")
		return
	}

	switch args[0] {
	case "init":
		if len(args) >= 2 {
			err := GoInit(args[1:])

			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}
	}
}

func GetArgs() []string {
	if len(os.Args) == 1 {
		return nil
	}
	return os.Args[1:]
}
