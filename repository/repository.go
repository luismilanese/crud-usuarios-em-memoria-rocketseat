package repository

import (
	"crudmemoria/api"

	"github.com/google/uuid"
)

func Create(db map[string]api.User, user api.User) {
	uuid := uuid.New().String()
	db[uuid] = user
}
