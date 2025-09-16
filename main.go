package main

import (
	"fmt"
	lesson2 "golang-basics/Lesson2"
	"math"
	"math/cmplx"
	"math/rand"
	"time"
)

var (
	ToBe   bool       = false
	MaxInt uint64     = 1<<64 - 1
	z      complex128 = cmplx.Sqrt(-5 + 12i)
)

const (
	// Create a huge number by shifting a 1 bit left 100 places.
	// In other words, the binary number that is 1 followed by 100 zeroes.
	Big = 1 << 100
	// Shift it right again 99 places, so we end up with 1<<1, or 2.
	Small = Big >> 99
)

var c, python, java bool
var i, j int = 1, 2

const ila, jeyyyarr bool = true, true

/*
by default, everything in this main.go is the lesson 1 which is the basics
*/
func main() {
	Print(add(32, 22))
	Print(subtract(3875627, 22))
	TimeToday()
	RandomNum()
	PiValue()

	//naked return
	a, b := swap("Hello World", "Hello GO")
	fmt.Println(a, b)
	fmt.Println(nakedReturn(17))
	//variables
	fmt.Println(i, c, !python, java)
	var golang, rust, cobol = true, true, "no!"
	fmt.Println(i, j, golang, rust, cobol)
	k := 3
	fmt.Println(i, j, k, golang, rust, cobol)

	//types
	fmt.Printf("Type: %T Value: %v\n", ToBe, ToBe)
	fmt.Printf("Type: %T Value: %v\n", MaxInt, MaxInt)
	fmt.Printf("Type: %T Value: %v\n", z, z)

	//initial types of a variables declared without initial value
	var integer int   //initial value is 0
	var float float64 //initial value is 0
	var boolean bool  //initial value is false
	var str string    //initial value is empty " "
	fmt.Printf("%v %v %v %q\n", integer, float, boolean, str)

	//type conversion
	i := 33
	f := float64(i)
	s := uint(f)
	fmt.Printf("Value of Type %T is %q", s, s)

	//type inference
	v := 42.777777 // change me!
	fmt.Printf("\nv is of type %T\n", v)

	//constants (cannot be shorthand declared)
	fmt.Printf("\nHey ila and jeyyyarr %v, %v \n", ila, jeyyyarr)

	//Numeric Constants
	fmt.Println(needInt(Small))
	fmt.Println(needFloat(Small))
	fmt.Println(needFloat(Big))

	//This is the Lesson 2 package, go to Lesson2/lesson2.go
	lesson2.Lesson2()

}

// Print something returned by a function
func Print(str any) {
	fmt.Println(str)
}

func TimeToday() {
	fmt.Println("The time is", time.Now())
}

func RandomNum() {
	fmt.Println("Random Number is", rand.Intn(100))
}

func PiValue() {
	fmt.Println("Value of Pi is", math.Pi)
}

func add(x, y int) int {
	return x + y
}

func subtract(x, y int) int {
	return x - y
}

func swap(x, y string) (string, string) {
	return y, x
}

func nakedReturn(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

func needInt(x int) int { return x*10 + 1 }
func needFloat(x float64) float64 {
	return x * 0.1
}
