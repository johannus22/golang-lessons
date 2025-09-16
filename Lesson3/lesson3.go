package lesson3

import "fmt"

type Vertex struct {
	X int
	Y int
}

var (
	v1   = Vertex{1, 2}         // has type Vertex
	v2   = Vertex{X: 11, Y: 22} // Y:0 is implicit
	v3   = Vertex{}             // X:0 and Y:0
	ptr2 = &Vertex{1, 2}        // has type *Vertex
)

func Lesson3() {
	i, j := 42, 2701

	p := &i         // point to i
	fmt.Println(*p) // read i through the pointer
	*p = 21         // set i through the pointer
	fmt.Println(i)  // see the new value of i

	p = &j         // point to j
	*p = *p / 37   // divide j through the pointer
	fmt.Println(j) // see the new value of j

	//prints the Vertex struct
	fmt.Println(Vertex{1, 2})

	//pointers to structs
	v := Vertex{1, 2}
	ptr := &v
	ptr.X = 1e6
	fmt.Println(v)

	//struct literals
	fmt.Println(v1, ptr2, v2, v3)
}
