//go:build ignore

// Conditional statements. switch cases do not fall through.
package main

import (
	"fmt"
)

func main() {
	score := 78
	switch {
	case score >= 85:
		fmt.Println("grade A")
	case score >= 70:
		fmt.Println("grade B")
	default:
		fmt.Println("grade C")
	}

	if rest := score % 10; rest != 0 {
		fmt.Println("remainder", rest)
	}

	for day := 1; day <= 8; day++ {
		switch day {
		case 6, 7:
			fmt.Println(day, "weekend")
		case 1, 2, 3, 4, 5:
			fmt.Println(day, "workday")
		default:
			fmt.Println(day, "invalid")
		}
	}
}
