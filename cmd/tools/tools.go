package tools

import (
	"fmt"
	"log"
)

func CheckNilError(err error, msg string) {
	if err != nil {
		fmt.Println(err.Error())
		log.Fatalln(msg)
	}
}
