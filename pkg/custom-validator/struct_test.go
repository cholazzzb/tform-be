package customvalidator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	customvalidator "github.com/cholazzzb/tform-be/pkg/custom-validator"
)

type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=8,max=32"`
	Password string `json:"password" validate:"required,min=8,max=32"`
}

func TestRegisterValidation(t *testing.T) {
	passed := RegisterRequest{Username: "username", Password: "password"}
	errors1 := customvalidator.Validate(passed)
	assert.Equal(t, []customvalidator.ValidatorError(nil), errors1, "Right struct should not get validate error")

	notPassed := RegisterRequest{}
	errors2 := customvalidator.Validate(notPassed)
	assert.Equal(t,
		[]customvalidator.ValidatorError{
			{Field: "Username", Message: "This field is required"},
			{Field: "Password", Message: "This field is required"},
		},
		errors2, "Wrong Struct should not passing validation",
	)
}
