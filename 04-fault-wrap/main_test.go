package main

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/Southclaws/fault"
)

func TestAddPoint(t *testing.T) {
	userService := NewUserService(&sql.DB{})

	err := userService.AddPoint(context.TODO(), "ID-123", 10)
	if err != nil {
		// Demonstrate error wrapping features
		fmt.Printf("Error message: %v\n", err)

		chain := fault.Flatten(err)

		fmt.Printf("Error chain: %v\n", chain)

		fmt.Println("Error #0 is database error, therefore have no Location")
		fmt.Printf("Error[0] root: %v\n", chain[0].Message)
		fmt.Printf("Error[0] root location: %v\n", chain[0].Location)

		fmt.Println("Error #1 is fault's wrapped error, have Location field")
		fmt.Printf("Error[1] root: %v\n", chain[1].Message)
		fmt.Printf("Error[1] root location: %v\n", chain[1].Location)

		fmt.Println("\nStack trace:")
		fmt.Printf("%+v\n", err) // stacktrace
	}
}

// func TestInvalidPoints(t *testing.T) {
// 	userService := NewUserService(&sql.DB{})

// 	err := userService.AddPoint(context.TODO(), "ID-123", -10)
// 	if err != nil {
// 		fmt.Println("\n=== Testing Invalid Points ===")
// 		fmt.Println("Error:", err)
// 		fmt.Printf("Full details:\n%+v\n", err)
// 	}
// }

// func TestWithDescription(t *testing.T) {
// 	// Demonstrate using WithDesc for user-facing messages
// 	userService := NewUserService(&sql.DB{})

// 	err := userService.AddPoint(context.TODO(), "ID-123", 10)
// 	if err != nil {
// 		// Wrap with description for internal and user-facing messages
// 		wrappedErr := fault.Wrap(err,
// 			fmsg.WithDesc("Internal: failed to process user points", "Unable to add points to your account"))

// 		fmt.Println("\n=== Testing with Description ===")
// 		fmt.Println("Error:", wrappedErr)
// 		fmt.Printf("\nFull details:\n%+v\n", wrappedErr)
// 	}
// }
