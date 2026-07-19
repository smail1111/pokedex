package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower((text)))
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")

		if scanner.Scan() {
			input := cleanInput(scanner.Text())
			inputCommand, ok := getCommands()[input[0]]

			var arg string
			if len(input) > 1 {
				arg = input[1]
			} else {
				arg = ""
			}

			if !ok {
				fmt.Println("Unknown Command")
			} else {
				er := inputCommand.action(arg)
				if er != nil {
					fmt.Println(er.Error())
				}
				scanner.Err()
			}
		}
	}
}
