package demo7

import (
	"bytes"
	"fmt"
	"math/rand"
)

func LogTestDemo(str string) {
	arr := []string{"*", "=", "-", "#", "^"}
	for i := 0; i < len(str); i++ {
		randInt := rand.Intn(len(arr))
		b := bytes.Buffer{}
		for j := 0; j < 10; j++ {
			b.WriteString(arr[randInt])
		}
		fmt.Printf("%s %s\n", b.String(), string(str[i]))
	}
	return
}
