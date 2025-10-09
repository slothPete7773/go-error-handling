package main

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/pkg/errors"
)

func TestAddPoint(t *testing.T) {
	userService := NewUserService(&sql.DB{})

	err := userService.AddPoint(context.TODO(), "ID-123", 10)
	if err != nil {
		// Demonstrate error wrapping features
		fmt.Println("Error message:")
		fmt.Println(err) // error message with context

		cause := errors.Cause(err)
		fmt.Printf("\nOriginal error type: %T\n", cause) // original type error
		fmt.Printf("Cause: %v\n", cause)                 // cause of error

		fmt.Println("\nStack trace:")
		fmt.Printf("%+v\n", err) // stacktrace
	}
}
