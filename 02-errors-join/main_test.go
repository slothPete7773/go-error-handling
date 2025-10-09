package main

import (
	"context"
	"database/sql"
	"fmt"

	"testing"
)

func TestAddPoint(t *testing.T) {

	userService := NewUserService(&sql.DB{})

	err := userService.AddPoint(context.TODO(), "ID-123", 10)
	if err != nil {
		// Demonstrate error wrapping features
		fmt.Println("Error message:")
		fmt.Println(err.Error()) // error message with context

		fmt.Println("\nStack trace:")
		fmt.Printf("%+v\n", err) // stacktrace
	}

}
