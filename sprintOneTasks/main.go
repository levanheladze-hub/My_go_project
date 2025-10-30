package main

import (
	"fmt"
	"runtime"
)

func main() {
	////Задание 1
	//testSlice := make([]*int, 0)
	//for _, v := range []int{1, 2, 3, 4} {
	//    testSlice = append(testSlice, &v)
	//}
	//for _, v := range testSlice {
	//    fmt.Println(*v)
	//}

	////Задание 2
	//x := []int{}
	//x = append(x, 0) // cap 1
	//x = append(x, 1) // cap 2
	//x = append(x, 2) // cap 4
	//
	//y := append(x, 3) // cap 4
	//
	//z := append(x, 4) // cap 4
	//
	//fmt.Println(y, z)

	////Задание 3
	//a := []int{0, 0, 0}
	//fmt.Println(a)
	//
	//mod1(a)
	//fmt.Println(a)
	//// 100
	//mod2(a)
	//fmt.Println(a)
	////103

	////Задание 4
	//m := map[string]int{
	//	"one":   1,
	//	"two":   2,
	//	"three": 3,
	//	"four":  4,
	//}
	//
	//for k, v := range m {
	//	fmt.Println(k, v)
	//}
	//
	//q := &m["one"]
	//fmt.Println(*q)

	////Задание 5
	//digits := []int{1, 2, 3, 4, 5}
	//for _, d := range digits {
	//	defer fmt.Println(d)

	////Задание 6
	//s := []string{"a", "b", "c "}
	//add(s[1:2])
	//fmt.Println(s

	fmt.Println(runtime.NumCPU())
}

//func add(s []string) {
//	s = append(s, "x")
//}

//func mod1(s []int) {
//	if len(s) > 0 {
//		s[0] = 1
//	}
//	fmt.Println("Здесь вывод mod1: ")
//	fmt.Println(s)
//}

//func mod2(s []int) {
//	s[len(s)-1] = 3
//	s = append(s, 4, 5)
//	fmt.Println("Здесь вывод mod2: ")
//	fmt.Println(s)
//}
