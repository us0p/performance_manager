package controllers

import (
	"context"
	brules "performance_manager/src/bRules"
	"performance_manager/src/entities"
)

// The controler should take clean inputs and have no reference to frameworks.
// It must return a presentation of the data ready to be displayed.
type AuthController struct {
	AuthUC brules.AuthUC
}

func (ac AuthController) CreateUserController(ctx context.Context, email, name, pass string) (entities.User, error) {
	var u entities.User
	u, err := ac.AuthUC.AuthCreateUser(ctx, email, name, pass)
	if err != nil {
		return u, err
	}

	return u, nil
}
