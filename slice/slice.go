package main

import "fmt"

func main() {
	var courseName []string
	courseName = []string{"Go Programming", "Python Programming", "Java Programming", "JavaScript Programming"}
	// fmt.Println(courseName)
	courseName = append(courseName, "C Programming", "C++ Programming")
	// fmt.Println(courseName)

	// cousrseWeb := courseName[:4]
	cousrseWeb := courseName[4:6]
	fmt.Println(cousrseWeb)
}
