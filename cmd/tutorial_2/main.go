package main

import "fmt"

// Struct
type Person struct {
	name string
	age int8
}

type Employee struct {
	Person
	salary int
}

// Methods on a struct
func (p Person) getName() string {
	return p.name
}

// Interfaces
type Animal interface {
	eat() string
}

// Polymorphism
type Dog struct {}

func (d Dog) eat() string {
	return "Dog is eating"
}

func (p Person) eat() string {
	return "Person is eating"
}

func main() {
	var person Person = Person{name: "David", age: 25};
	person.name = "John"
	fmt.Println(person)

	var employee Employee = Employee{Person: Person{name: "David", age: 25}, salary: 100000};
	fmt.Println(employee)

	fmt.Println(person.getName())

	// Polymorphism
	var animal Animal = Dog{}
	fmt.Println(animal.eat())
}