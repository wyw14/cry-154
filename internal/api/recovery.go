package api

import (
	"errors"
	"fmt"
)

type UtilityFailure struct {
	Operation string
	Causes    []error
}

func (failure UtilityFailure) Error() string {
	return fmt.Sprintf("%s failed: %v", failure.Operation, errors.Join(failure.Causes...))
}

func (failure UtilityFailure) Unwrap() error {
	if len(failure.Causes) == 0 {
		return nil
	}
	return failure.Causes[len(failure.Causes)-1]
}

func WrapUtilityFailure(operation string, err error) error {
	if err == nil {
		return nil
	}
	causes := make([]error, 0)
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		causes = append(causes, joined.Unwrap()...)
	} else {
		causes = append(causes, err)
	}
	return UtilityFailure{Operation: operation, Causes: causes}
}

type OperationFailure struct {
	Operation string `json:"operation"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
}

func FailurePayload(operation string, err error) OperationFailure {
	message := ""
	if err != nil {
		message = err.Error()
	}
	return OperationFailure{Operation: operation, Message: message, Retryable: err != nil}
}
