package main

import (
	"fmt"
	"sort"
)



func main() {

	type Person struct {
		FirstName string
		LastName string
		Age int
	}

	people := []Person {
		{"Pat", "Dickenson", 23},
		{"Rage", "Dominic", 12},
		{"James", "Doakes", 43},
	}

	sort.Slice(people, func(i, j int) bool {
		return people[i].LastName < people[j].LastName
	})

	fmt.Println(people)
}