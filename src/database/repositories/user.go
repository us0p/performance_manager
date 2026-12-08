package repositories

import (
	"context"
	"performance_manager/src/database"
	"performance_manager/src/entities"
)

type UserRepository struct {
	DB *database.DB
}

func (ur UserRepository) CreateUser(ctx context.Context, usr entities.CreateUser) (entities.User, error) {
	if _, err := ur.DB.Exec(ctx,
		`
		INSERT INTO app_user (email, name, hashed_password)
		VALUES ($1, $2, $3);
	`,
		usr.Email, usr.Name, usr.Password,
	); err != nil {
		return entities.User{}, err
	}

	row := ur.DB.QueryRow(ctx,
		`
		SELECT id, email, name
		FROM app_user
		WHERE email = $1;
	`, usr.Email)

	var u entities.User

	if err := row.Scan(&u.ID, &u.Email, &u.Name); err != nil {
		return u, err
	}

	return u, nil
}
