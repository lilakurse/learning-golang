package examples

import "fmt"

type User struct {
	Name string
	Age  int
}

func (u User) IsAdult() bool {
	return u.Age >= 18
}

func Structs() {
	u := User{Name: "Alex", Age: 21}
	fmt.Printf("%s adult=%t\n", u.Name, u.IsAdult())
}

/*
func main() {
	Structs()
}
*/
