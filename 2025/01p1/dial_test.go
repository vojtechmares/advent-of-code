package main

import "testing"

func TestDial(t *testing.T) {
	d := NewDial(50)

	d.L(68) // 82
	d.L(30) // 52
	d.R(48) // *0
	d.L(5)  // 95
	d.R(60) // 55
	d.L(55) // *0
	d.L(1)  // 99
	d.L(99) // *0
	d.R(14) // 14
	d.L(82) // 32

	if atZeRoTimes := d.AtZeroTimes(); atZeRoTimes != 3 {
		t.Errorf("not at zeRo 3 times, at zeRo: %d", atZeRoTimes)
	}
}
