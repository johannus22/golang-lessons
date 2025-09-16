package lesson4

import (
	"fmt"
	"strings"
)

type Vertex struct {
	Lat, Long float64
}

var m = map[string]Vertex{
	"Bell Labs": {40.68433, -74.39967},
	"Google":    {37.42202, -122.08408},
}

var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}

func Lesson4() {
	//Arrays and slice
	var a [2]string
	a[0] = "Hello"
	a[1] = "World"
	fmt.Println(a[0], a[1])
	fmt.Println(a)

	evenNums := [10]int{2, 4, 8, 10}
	fmt.Println(evenNums)
	var slice []int = evenNums[1:4]
	fmt.Println(slice)

	//slice literals
	q := []int{2, 3, 5, 7, 11, 13}
	fmt.Println(q)

	r := []bool{true, false, true, true, false, true}
	fmt.Println(r)

	s := []struct {
		i int
		b bool
	}{
		{2, true},
		{3, false},
		{5, true},
		{7, true},
		{11, false},
		{13, true},
	}
	fmt.Println(s)

	n := []int{2, 3, 5, 7, 11, 13}
	printSlice(n)

	// Slice the slice to give it zero length.
	n = n[:0]
	printSlice(n)

	// Extend its length.
	n = n[:4]
	printSlice(n)

	// Drop its first two values.
	n = n[2:]
	printSlice(n)

	//2d array marix
	board := [][]string{
		[]string{"_", "_", "_"},
		[]string{"_", "_", "_"},
		[]string{"_", "_", "_"},
	}

	// The players take turns.
	board[0][0] = "X"
	board[2][2] = "O"
	board[1][2] = "X"
	board[1][0] = "O"
	board[0][2] = "X"

	for i := range len(board) {
		fmt.Printf("%s\n", strings.Join(board[i], " "))
	}

	var strAppend []int
	printSlice(strAppend)

	// append works on nil slices.
	strAppend = append(strAppend, 0)
	printSlice(strAppend)

	// The slice grows as needed.
	strAppend = append(strAppend, 1)
	printSlice(strAppend)

	// We can add more than one element at a time.
	strAppend = append(strAppend, 2, 3, 4, 5, 6, 7)
	printSlice(strAppend)

	//loop through array
	for i, v := range pow {
		fmt.Printf("2**%d = %d\n", i, v)
	}

	//vertex (see declarations above)
	fmt.Println(m)
}

func printSlice(n []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(n), cap(n), n)
}
