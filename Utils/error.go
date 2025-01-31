package utils

import (
	"fmt"
	"log"
)

func Error(err error, Response string) {
	if err != nil {
		fmt.Println(Response)
		log.Fatal(err)
	}
}
