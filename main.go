package main

import (
	"fmt"
	lesson1 "golang-basics/Lesson1"
	lesson2 "golang-basics/Lesson2"
	lesson3 "golang-basics/Lesson3"
	lesson4 "golang-basics/Lesson4"
)

func main() {
	Divider("1", "Basics")
	lesson1.Lesson1()
	Divider("2", "Loops & Conditions")
	lesson2.Lesson2()
	Divider("3", "Pointers and Struct")
	lesson3.Lesson3()
	Divider("4", "Arrays")
	lesson4.Lesson4()
}

func Divider(lessonNum, lessonType string) {
	fmt.Println("\n=================================================================")
	fmt.Printf("Lesson %v is about %v, see Lesson%v/lesson%v.go\n", lessonNum, lessonType, lessonNum, lessonNum)
	fmt.Println("===================================================================")
}
