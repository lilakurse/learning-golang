package examples

import "fmt"

func Maps() {
	words := []string{"go", "is", "fun", "go", "go"}
	counts := make(map[string]int)
	for _, w := range words {
		counts[w]++
	}
	fmt.Println(counts)
}

/*
func main() {
	Maps()
}
*/
