package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	d := NewDial(50)

	atZeroTimes, err := ApplySequenceFromFile(d, "./aoc-01-input.txt")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Printf("at zero times: %d", atZeroTimes)
}

func ApplySequenceFromFile(d *Dial, path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		row := scanner.Text()

		strLN, isL := strings.CutPrefix(row, "L")
		strRN, isR := strings.CutPrefix(row, "R")
		if isL {
			fmt.Printf("L%s\n", strLN)

			l, convErr := strconv.Atoi(strLN)
			if convErr != nil {
				return 0, fmt.Errorf("failed to parse string to number: %v", convErr)
			}

			d.L(l)

		} else if isR {
			fmt.Printf("R%s\n", strRN)

			r, convErr := strconv.Atoi(strRN)
			if convErr != nil {
				return 0, fmt.Errorf("failed to parse string to number: %v", convErr)
			}

			d.R(r)
		} else {
			return 0, fmt.Errorf("did not detect either L or R")
		}
	}

	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("error while reading the file (scanner): %v", err)
	}

	return d.AtZeroTimes(), nil
}
