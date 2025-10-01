package model

import "github.com/go-playground/validator/v10"

var validate = validator.New()

func (r *CreateSubscriptionRequest) Validate() error {
	return validate.Struct(r)
}
