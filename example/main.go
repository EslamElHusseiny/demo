package main

import (
	"fmt"
	"github.com/eslamelhusseiny/demo/v2"
)

func main() {
	calc := demo.New()
	
	sum := calc.Add(10, 5)
	product := calc.Multiply(4, 7)
	
	fmt.Printf("10 + 5 = %d\n", sum)
	fmt.Printf("4 * 7 = %d\n", product)
	fmt.Println(demo.Greet("Developer"))
}
