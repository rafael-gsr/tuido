// Package repository is the connection between the application and the database
package repository

import "database/sql"

type TasksRepository struct {
	db *sql.DB
}

func (repository *TasksRepository) Get() {}

func (repository *TasksRepository) GetOne(id string) {}

func (repository *TasksRepository) Put() {}

func (repository *TasksRepository) Create() {}

func (repository *TasksRepository) Delete() {}
