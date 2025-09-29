package main

type MultiOperator string

const (
	And MultiOperator = "and"
	Or  MultiOperator = "or"
)

type SingleOperator string

const (
	Equal    SingleOperator = "eq"
	NotEqual SingleOperator = "ne"
)
