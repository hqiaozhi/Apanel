package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"Apanel/app/client"
	"Apanel/app/model"
	"Apanel/app/repository"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
)

type ServerService interface {
	AddServer(name, host string, port int, user, password string) error
	UpdateServer(id, name, host string, port int, user, password string) error
	RemoveServer(id string) error
	GetServers() ([]*model.SSHServer, error)
	GetServer(id string) (*model.SSHServer, error)
	GetServerStats(id string) *model.ServerDetail
}

type ServerServiceImpl struct {
	ctx       context.Context
	repo      repository.ServerRepository
	sshClient client.SSHClient
}

func NewServerService(repo repository.ServerRepository, sshClient client.SSHClient) ServerService {
	return &ServerServiceImpl{
		repo:      repo,
		sshClient: sshClient,
	}
}

func (s *ServerServiceImpl) SetContext(ctx context.Context) {
	s.ctx = ctx
}

func (s *ServerServiceImpl) AddServer(name, host string, port int, user, password string) error {
	id := fmt.Sprintf("%s@%s:%d", user, host, port)

	existing, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to check existing server: %w", err)
	}
	if existing != nil {
		return fmt.Errorf("server already exists")
	}

	server := &model.SSHServer{
		ID:       id,
		Name:     name,
		Host:     host,
		Port:     port,
		User:     user,
		Password: password,
		Status:   "unknown",
	}

	if err := s.repo.Create(server); err != nil {
		return fmt.Errorf("failed to create server: %w", err)
	}

	if s.ctx != nil {
		runtime.EventsEmit(s.ctx, "server-added", server)
	}
	return nil
}

func (s *ServerServiceImpl) RemoveServer(id string) error {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to check existing server: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("server not found")
	}

	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete server: %w", err)
	}

	if s.ctx != nil {
		runtime.EventsEmit(s.ctx, "server-removed", id)
	}
	return nil
}

func (s *ServerServiceImpl) UpdateServer(id, name, host string, port int, user, password string) error {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to check existing server: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("server not found")
	}

	newID := fmt.Sprintf("%s@%s:%d", user, host, port)
	
	if newID != id {
		other, err := s.repo.GetByID(newID)
		if err != nil {
			return fmt.Errorf("failed to check existing server: %w", err)
		}
		if other != nil {
			return fmt.Errorf("server with this host/port/user already exists")
		}
		
		if err := s.repo.Delete(id); err != nil {
			return fmt.Errorf("failed to delete old server: %w", err)
		}
		
		existing.ID = newID
	}

	existing.Name = name
	existing.Host = host
	existing.Port = port
	existing.User = user
	if password != "" {
		existing.Password = password
	}

	if newID != id {
		if err := s.repo.Create(existing); err != nil {
			return fmt.Errorf("failed to create server: %w", err)
		}
	} else {
		if err := s.repo.Update(existing); err != nil {
			return fmt.Errorf("failed to update server: %w", err)
		}
	}

	if s.ctx != nil {
		runtime.EventsEmit(s.ctx, "server-updated", existing)
	}
	return nil
}

func (s *ServerServiceImpl) GetServers() ([]*model.SSHServer, error) {
	return s.repo.GetAll()
}

func (s *ServerServiceImpl) GetServer(id string) (*model.SSHServer, error) {
	return s.repo.GetByID(id)
}

func (s *ServerServiceImpl) GetServerStats(id string) *model.ServerDetail {
	detail := &model.ServerDetail{}

	server, err := s.repo.GetByID(id)
	if err != nil || server == nil {
		detail.Error = "server not found"
		return detail
	}

	detail.Server = server

	sshConn, err := s.sshClient.Connect(server)
	if err != nil {
		server.Status = "offline"
		detail.Error = err.Error()
		server.LastCheck = time.Now().Format("2006-01-02 15:04:05")
		_ = s.repo.Update(server)
		if s.ctx != nil {
			runtime.EventsEmit(s.ctx, "server-status-update", server)
		}
		return detail
	}
	defer sshConn.Close()

	server.Status = "online"
	server.LastCheck = time.Now().Format("2006-01-02 15:04:05")

	stats := &model.ServerStats{}
	detail.Stats = stats

	s.collectStats(sshConn, stats)

	_ = s.repo.Update(server)
	if s.ctx != nil {
		runtime.EventsEmit(s.ctx, "server-status-update", server)
	}
	return detail
}

func (s *ServerServiceImpl) collectStats(client *ssh.Client, stats *model.ServerStats) {
	cpuCmd := "top -bn1 | grep 'Cpu(s)' | awk '{print $2}' | cut -d'%' -f1"
	if output, err := s.sshClient.RunCommand(client, cpuCmd); err == nil {
		stats.CPUPercent = strings.TrimSpace(output) + "%"
	}

	memCmd := "free -m | awk 'NR==2{printf \"%.1f %.1f %.1f\", $3, $2, $3*100/$2}'"
	if output, err := s.sshClient.RunCommand(client, memCmd); err == nil {
		parts := strings.Fields(output)
		if len(parts) >= 3 {
			stats.MemUsed = parts[0] + " MB"
			stats.MemTotal = parts[1] + " MB"
			stats.MemPercent = parts[2] + "%"
		}
	}

	diskCmd := "df -h / | awk 'NR==2{printf \"%s %s %s\", $3, $2, $5}'"
	if output, err := s.sshClient.RunCommand(client, diskCmd); err == nil {
		parts := strings.Fields(output)
		if len(parts) >= 3 {
			stats.DiskUsed = parts[0]
			stats.DiskTotal = parts[1]
			stats.DiskPercent = parts[2]
		}
	}

	loadCmd := "cat /proc/loadavg | awk '{print $1, $2, $3}'"
	if output, err := s.sshClient.RunCommand(client, loadCmd); err == nil {
		stats.LoadAvg = strings.TrimSpace(output)
	}

	uptimeCmd := "uptime -p 2>/dev/null || uptime | awk -F'up ' '{print $2}' | awk -F',' '{print $1}'"
	if output, err := s.sshClient.RunCommand(client, uptimeCmd); err == nil {
		stats.Uptime = strings.TrimSpace(output)
	}

	netCmd := "cat /proc/net/dev | grep -E 'eth0|ens|wlan|enp' | awk '{print $2, $10}'"
	if output, err := s.sshClient.RunCommand(client, netCmd); err == nil {
		parts := strings.Fields(output)
		if len(parts) >= 2 {
			rx, _ := strconv.ParseInt(parts[0], 10, 64)
			tx, _ := strconv.ParseInt(parts[1], 10, 64)
			stats.NetRX = formatBytes(rx)
			stats.NetTX = formatBytes(tx)
		}
	}
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
