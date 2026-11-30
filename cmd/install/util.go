package main

import (
	"bufio"
)

// readLineFrom reads a single line from scan, trimming the trailing newline.
func readLineFrom(scan *bufio.Scanner) string {
	if scan.Scan() {
		return scan.Text()
	}
	return ""
}
