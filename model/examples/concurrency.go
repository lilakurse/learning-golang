package examples

import "fmt"

func Concurrency() {
	ch := make(chan int)
	go func() {
		sum := 0
		for i := 1; i <= 5; i++ {
			sum += i
		}
		ch <- sum
	}()

	result := <-ch
	fmt.Println("sum:", result)
}

/*
func main() {
	Concurrency()
}
*/
