package repository

import (
	"TodoPet"
	"github.com/jmoiron/sqlx"
)

type Authorization interface {
	CreateUser(user TodoPet.User) (int, error)
	GetUser(username, password string) (TodoPet.User, error)
}

type TodoList interface {
	Create(userId int, list TodoPet.TodoList) (int, error)
	GetAll(userId int) ([]TodoPet.TodoList, error)
	GetById(userId, listId int) (TodoPet.TodoList, error)
	Delete(userId, listId int) error
	Update(userId, listId int, input TodoPet.UpdateListInput) error
}

type TodoItem interface {
	Create(listId int, item TodoPet.TodoItem) (int, error)
	GetAll(userId, listId int) ([]TodoPet.TodoItem, error)
	GetById(userId, itemId int) (TodoPet.TodoItem, error)
	Delete(userId, itemId int) error
	Update(userId, itemId int, input TodoPet.UpdateItemInput) error
}

type Repository struct {
	Authorization
	TodoList
	TodoItem
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		TodoList:      NewTodoListPostgres(db),
		TodoItem:      NewTodoItemPostgres(db),
	}
}
