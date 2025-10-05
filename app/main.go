package main

import (
	"app/cli"
	"fmt"
)

func main() {
	err := cli.ParseCLIArgs()
	if err != nil {
		fmt.Print("Произошла ошибка ", err)
	}
}
