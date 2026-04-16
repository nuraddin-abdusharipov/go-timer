package main

import (
	"fmt"
	"time"
)

func main() {
	seconds := 5

	fmt.Println("Timer boshlandi...")

	for i := seconds; i > 0; i-- {
		fmt.Println(i, "...")
		time.Sleep(1 * time.Second)
	}

	fmt.Println("Vaqt tugadi!")
}
