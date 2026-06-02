package main

import "fmt"

var age int = 18

var nums = []int{10, 20, 39}

func main() {

	user := map[string]string{
		"name": "hashin",
		"age":  "21",
	}
	// delete(user, "name")

	fmt.Println(user)

	value, ok := user["name"]
	if ok {
		fmt.Println(true, value)
	} else {
		fmt.Println("no value")
	}
	// for i := 1; i <= 6; i++ {
	// 	fmt.Println(nums)
	nums = append(nums, 40)
	fmt.Println(cap(nums))
}
