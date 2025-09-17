package container

import (
	"database/sql"
	"project_test/golang/internal/handler"
	"project_test/golang/internal/repository"
	"project_test/golang/internal/service"
)

type container struct {
	UsersHandler *handler.UsersHandler
}

func NewContainer(db *sql.DB) *container {

	userRepo := repository.NewPostgresUsersRepository(db)

	userService := service.NewUsersService(userRepo)

	userHandler := handler.NewUsersHandler(userService)
	return &container{
		UsersHandler: userHandler,
	}

}
