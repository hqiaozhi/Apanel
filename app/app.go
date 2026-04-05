package app

import (
	"context"
	"os"
	"path/filepath"

	"Apanel/app/client"
	"Apanel/app/model"
	"Apanel/app/repository"
	"Apanel/app/service"
)

type App struct {
	ctx     context.Context
	service service.ServerService
	repo    repository.ServerRepository
}

func NewApp() *App {
	return &App{}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	dbPath := filepath.Join(homeDir, ".ssh-monitor", "data.db")

	repo, err := repository.NewSQLiteRepository(dbPath)
	if err != nil {
		panic("failed to initialize database: " + err.Error())
	}
	a.repo = repo

	sshClient := client.NewSSHClient()

	svc := service.NewServerService(repo, sshClient)
	if svcWithCtx, ok := svc.(*service.ServerServiceImpl); ok {
		svcWithCtx.SetContext(ctx)
	}
	a.service = svc
}

func (a *App) Shutdown(ctx context.Context) {
	if a.repo != nil {
		_ = a.repo.Close()
	}
}

func (a *App) AddServer(name, host string, port int, user, password string) error {
	return a.service.AddServer(name, host, port, user, password)
}

func (a *App) UpdateServer(id, name, host string, port int, user, password string) error {
	return a.service.UpdateServer(id, name, host, port, user, password)
}

func (a *App) RemoveServer(id string) error {
	return a.service.RemoveServer(id)
}

func (a *App) GetServers() []*model.SSHServer {
	servers, err := a.service.GetServers()
	if err != nil {
		return []*model.SSHServer{}
	}
	return servers
}

func (a *App) GetServerStats(id string) *model.ServerDetail {
	return a.service.GetServerStats(id)
}
