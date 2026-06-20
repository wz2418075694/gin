package main

import (
	"log"
	"reflect"
)

func main() {
	var a int32
	a = 10
	t := reflect.TypeOf(a)
	log.Println(t)
	v := reflect.ValueOf(a)
	log.Println(v)
}
