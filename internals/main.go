package internals

import "fmt"

func HelloFromGibtty() {
	fmt.Println(helloText())
}

func helloText() string {
	return "Hello From Gibtty"
}
