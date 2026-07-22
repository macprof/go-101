package main

import "os"

func main() {
	data1 := []byte("hello world")
	err := os.WriteFile("file/data.txt", data1, 0644)

	if err != nil {
		panic(err)
	}

	f, err := os.Create("employeeName")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	data2 := []byte("mac\n mac2")
	err1 := os.WriteFile("file/employeeName.txt", data2, 0644)
	if err != nil {
		panic(err1)
	}

}
