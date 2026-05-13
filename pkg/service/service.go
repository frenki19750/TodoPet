package service

import (
	"TodoPet"
	"TodoPet/pkg/repository"
)

type Authorization interface {
	CreateUser(user TodoPet.User) (int, error)
	GenerateToken(username, password string) (string, error)
	ParseToken(token string) (int, error)
}

type TodoList interface {
	Create(userId int, list TodoPet.TodoList) (int, error)
	GetAll(userId int) ([]TodoPet.TodoList, error)
	GetById(userId, listId int) (TodoPet.TodoList, error)
	Delete(userId, listId int) error
	Update(userId, listId int, input TodoPet.UpdateListInput) error
}

type TodoItem interface {
	Create(userId, listId int, item TodoPet.TodoItem) (int, error)
	GetAll(userId, listId int) ([]TodoPet.TodoItem, error)
	GetById(userId, itemId int) (TodoPet.TodoItem, error)
	Delete(userId, itemId int) error
	Update(userId, itemId int, input TodoPet.UpdateItemInput) error
}

type Service struct {
	Authorization
	TodoList
	TodoItem
}

func NewService(repos *repository.Repository) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization),
		TodoList:      NewTodoListService(repos.TodoList),
		TodoItem:      NewTodoItemService(repos.TodoItem, repos.TodoList),
	}
}
