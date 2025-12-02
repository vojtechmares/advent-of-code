package main

import "fmt"

type Dial struct {
	cursor      int
	atZeroTimes int
}

func NewDial(cursorStartAt int) *Dial {
	d := &Dial{
		cursor: cursorStartAt,
	}

	return d
}

func (d *Dial) L(n int) {
	fmt.Printf("L%d -> R%d\n", n, 100-n)

	d.R(100 - n)
}

func (d *Dial) R(n int) {
	cursor := d.cursor
	cursor = cursor + n
	cursor = cursor % 100
	d.cursor = cursor

	if d.cursor == 0 {
		fmt.Println("cursor is at zero!")
		d.atZeroTimes++
	}

	fmt.Printf("R%d: %d\n", n, d.cursor)
}

func (d *Dial) AtZeroTimes() int {
	return d.atZeroTimes
}
