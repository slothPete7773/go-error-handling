package fault

import (
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fmsg"
	"github.com/pkg/errors"
)

func DoSomething() (int, error) {
	return 0, fault.Wrap(errors.New("Unexpected error"), fmsg.With("Found error"))
}

func Wrap() error {
	_, err := DoSomething()
	if err != nil {
		return fault.Wrap(err)
	}

	return nil
}

func WrapWithDescription() error {
	_, err := DoSomething()
	if err != nil {
		return fault.Wrap(err, fmsg.WithDesc("This is internal message", "Message for end-user"))
	}

	return nil
}
