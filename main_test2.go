package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fmsg"
)

// func main() {

// 	err := fault.Wrap()
// 	if err != nil {
// 		fmt.Printf("fault: %+v", err)
// 	}

// 	err = fault.Wrap()
// 	if err != nil {
// 		fmt.Printf("fault: %+v", err)
// 	}

// }

func divider() {
	fmt.Println("----------------------")
}

func TestWrap(t *testing.T) {
	err := fault.Wrap(errors.New("Unexpected error"))
	if err != nil {
		fmt.Printf("%+v", err)
	}
}

func TestNestedWrap(t *testing.T) {
	err := fault.Wrap(errors.New("Unexpected error"))
	err = fault.Wrap(err, fmsg.With("Nested wrapped error"))
	if err != nil {
		fmt.Printf("%+v", err)
	}
}

func TestWrapWithDescription(t *testing.T) {
	err := fault.Wrap(errors.New("Error not  found"), fmsg.WithDesc("This is internal message", "End-user message"))

	if err != nil {
		fmt.Printf("%+v\n", err)
		divider()
		fmt.Printf("%+v\n", fmsg.GetIssue(err))
	}
}
