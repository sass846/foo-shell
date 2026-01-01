package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	for true {
		fmt.Print("$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Println("Error: ", err)
		}
		command = strings.TrimSpace(command)
		if command == "exit" {
			break
		}
		fmt.Println(command + ": command not found")
	}
}
