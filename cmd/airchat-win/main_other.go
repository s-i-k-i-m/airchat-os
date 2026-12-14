//go:build !windows

package main

import "fmt"

func main() {
	fmt.Println("airchat-win is only for Windows; use airchatd on Linux.")
}
