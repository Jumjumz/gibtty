package internals

import "fmt"

func HelloFromGibtty() {
	fmt.Println(helloText("Hello"))
}

func helloText(greeting string) string {
	return greeting + " From Gibtty"
}
