package main

import "fmt"

func main() {

	s := make([]int, 5)
	for i, _ := range s {
		s[i] = i + 1
	}

	Insert(s)
	Delete(s)
	Reverse(s)
	Search(s)

}

func Insert(x []int) {
	pos := 2
	val := 99
	copy(x[pos+1:], x[pos:])
	x[pos] = val

	fmt.Println("After inserting value at position:", x)

}

func Delete(x []int) {
	pos := 2
	copy(x[pos:], x[pos+1:])
	x = x[:len(x)-1]
	fmt.Println("After deleting value at position:", x)

}

func Reverse(x []int) {

	i := 0
	j := len(x) - 1
	for i < j {
		x[i], x[j] = x[j], x[i]
		i++
		j--
	}

	fmt.Println("Reversed slice:", x)

}

func Search(x []int) {

	val := 4
	for i, _ := range x {
		if x[i] == val {
			fmt.Println("Found it:", x[i])
		}
	}

}
