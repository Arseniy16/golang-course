package main

import (
	"fmt"
	"reflect"
)

type SomeStruct struct {
	SomeValue int64
}

func (s SomeStruct) PrintValue() {
	fmt.Println("value of SomeValue:", s.SomeValue)
}

func main() {

	var a SomeStruct

	aType := reflect.TypeOf(a)
	fmt.Println("type of a:", aType)

	newA := reflect.New(aType).Elem()

	newA.FieldByName("SomeValue").SetInt(3)

	aStruct := newA.Interface().(SomeStruct)
	fmt.Println("new object:", aStruct)

	aStruct.SomeValue = 6

	printNameMethod := reflect.ValueOf(aStruct).MethodByName("PrintValue")
	if printNameMethod.IsValid() {
		printNameMethod.Call([]reflect.Value{})
	}
}
