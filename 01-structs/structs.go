// 1. Nested Struct
// 2. Zero Value
// 3. Anonymous Struct
// 4. Struct Comparison
// 5. Value Type Behavior
// 6. Empty Struct

package main

import (
	"fmt"
	"unsafe"
)

// nested struct to be used inside user
type Address struct {
	City    string
	Country string
}

// defining a struct
type User struct {
	Name    string
	Email   string
	Age     int
	Address Address // nested struct
}

func main() {
	// 1. creating a user struct instance
	u1 := User{
		Name:  "Maria",
		Email: "maria@gmail.com",
		Age:   23,
		Address: Address{
			City:    "California",
			Country: "United States",
		},
	}

	// accessing & modifying fields using dot notation
	fmt.Println("=== 1. Basic & Nested Struct ===")
	fmt.Println("Name:", u1.Name)
	fmt.Println("Email:", u1.Email)
	fmt.Println("Age:", u1.Age)
	fmt.Println("City:", u1.Address.City)

	u1.Age = 24
	u1.Address.City = "Boston"
	fmt.Println("Updated Age:", u1.Age)
	fmt.Println("Updated City:", u1.Address.City)

	// 2. zero value (default values when fields are not set: "", 0)
	fmt.Println("\n=== 2. Zero Value ===")
	var emptyUser User
	fmt.Printf("Zero value user: %+v\n", emptyUser)

	// 3. anonymous struct (useful for one-time use)
	fmt.Println("\n=== 3. Anonymous Struct ===")
	tempConfig := struct {
		Host string
		Port int
	}{
		Host: "localhost",
		Port: 8080,
	}
	fmt.Printf("Temp Config: %+v\n", tempConfig)

	// 4. struct comparison (comparing structs with ==)
	fmt.Println("\n=== 4. Struct Comparison ===")
	a1 := Address{City: "Austin", Country: "United States"}
	a2 := Address{City: "Austin", Country: "United States"}
	a3 := Address{City: "Houston", Country: "United States"}
	fmt.Println("a1 == a2:", a1 == a2) // true
	fmt.Println("a1 == a3:", a1 == a3) // false
	// note: structs with slice, map, or func fields cannot be compared directly with ==

	// 5. value type behavior (creates a copy, original stays unchanged)
	fmt.Println("\n=== 5. Value Type Behavior ===")
	u2 := u1
	u2.Name = "Anna"
	fmt.Println("Original u1 Name:", u1.Name) // Maria (unchanged)
	fmt.Println("Copy u2 Name:    ", u2.Name) // Anna

	tryToUpdateAge(u1)
	fmt.Println("After function call, u1 Age:", u1.Age) // 24 (unchanged)

	// 6. empty struct (takes 0 bytes of memory)
	fmt.Println("\n=== 6. Empty Struct ===")
	var empty struct{}
	fmt.Printf("Size of empty struct: %d bytes\n", unsafe.Sizeof(empty))

	// empty struct is commonly used to implement sets in go
	visited := make(map[string]struct{})
	visited["Seattle"] = struct{}{}
	_, exists := visited["Seattle"]
	fmt.Println("Seattle exists in set:", exists)
}

func tryToUpdateAge(u User) {
	u.Age = 99 // only modifies the local copy
}
