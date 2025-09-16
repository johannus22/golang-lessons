package lesson2

import (
	"fmt"
	"math"
	"runtime"
)

func Lesson2() {
	sum := 0
	for i := range 10 {
		sum += i
	}
	fmt.Println(sum)

	sum2 := 1
	for sum2 < 2000 {
		sum2 += sum2
	}
	fmt.Println(sum2)

	//while is spelled as for in go
	k := 1
	for k < 1000 {
		fmt.Println(k)
		k += k
	}

	fmt.Println(sqrt(2), sqrt(-4))

	fmt.Println(
		pow(3, 2, 10),
		pow(3, 3, 20),
	)

	fmt.Print("Go runs on ")
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("macOS.")
	case "linux":
		fmt.Println("Linux.")
	default:
		// freebsd, openbsd,
		// plan9, windows...
		fmt.Printf("%s.\n", os)
	}
}

func sqrt(x float64) string {
	if x < 0 {
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}

func pow(x, n, lim float64) float64 {
	//computes the math.Pow(x,n) and asigns it to v then checking if v is less than lim
	if v := math.Pow(x, n); v < lim {
		return v
	} else {
		fmt.Printf("%g >= %g\n", v, lim)
	}
	return lim
}
