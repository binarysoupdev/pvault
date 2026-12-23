package util

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"golang.org/x/term"
)

func Prompt(prompt string) string {
	fmt.Print(prompt)
	return readStdin()
}

func PromptPassword(prompt string) string {
	fmt.Print(prompt)

	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		return readStdin()
	}

	fmt.Println()
	return string(password)
}

func PromptNumber(prompt string, min, max int) int {
	for {
		if num, err := strconv.Atoi(Prompt(prompt)); err == nil && num >= min && num <= max {
			return num
		}
	}
}

func readStdin() string {
	res, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return res[:len(res)-1]
}
