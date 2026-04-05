package repository

import "Apanel/app/model"

type ServerRepository interface {
	GetAll() ([]*model.SSHServer, error)
	GetByID(id string) (*model.SSHServer, error)
	Create(server *model.SSHServer) error
	Update(server *model.SSHServer) error
	Delete(id string) error
	Close() error
}
