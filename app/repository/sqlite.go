package repository

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"Apanel/app/model"

	_ "github.com/mattn/go-sqlite3"
)

type SQLiteRepository struct {
	db *sql.DB
	mu sync.RWMutex
}

func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	repo := &SQLiteRepository{db: db}
	if err := repo.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return repo, nil
}

func (r *SQLiteRepository) initSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS servers (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		host TEXT NOT NULL,
		port INTEGER NOT NULL,
		user TEXT NOT NULL,
		password TEXT NOT NULL,
		status TEXT DEFAULT 'unknown',
		last_check TEXT DEFAULT ''
	);`
	_, err := r.db.Exec(query)
	return err
}

func (r *SQLiteRepository) GetAll() ([]*model.SSHServer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	query := "SELECT id, name, host, port, user, password, status, last_check FROM servers"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var servers []*model.SSHServer
	for rows.Next() {
		server := &model.SSHServer{}
		err := rows.Scan(
			&server.ID,
			&server.Name,
			&server.Host,
			&server.Port,
			&server.User,
			&server.Password,
			&server.Status,
			&server.LastCheck,
		)
		if err != nil {
			return nil, err
		}
		servers = append(servers, server)
	}
	return servers, rows.Err()
}

func (r *SQLiteRepository) GetByID(id string) (*model.SSHServer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	query := "SELECT id, name, host, port, user, password, status, last_check FROM servers WHERE id = ?"
	server := &model.SSHServer{}
	err := r.db.QueryRow(query, id).Scan(
		&server.ID,
		&server.Name,
		&server.Host,
		&server.Port,
		&server.User,
		&server.Password,
		&server.Status,
		&server.LastCheck,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return server, nil
}

func (r *SQLiteRepository) Create(server *model.SSHServer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	query := "INSERT INTO servers (id, name, host, port, user, password, status, last_check) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
	_, err := r.db.Exec(query,
		server.ID,
		server.Name,
		server.Host,
		server.Port,
		server.User,
		server.Password,
		server.Status,
		server.LastCheck,
	)
	return err
}

func (r *SQLiteRepository) Update(server *model.SSHServer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	query := "UPDATE servers SET name = ?, host = ?, port = ?, user = ?, password = ?, status = ?, last_check = ? WHERE id = ?"
	_, err := r.db.Exec(query,
		server.Name,
		server.Host,
		server.Port,
		server.User,
		server.Password,
		server.Status,
		server.LastCheck,
		server.ID,
	)
	return err
}

func (r *SQLiteRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	query := "DELETE FROM servers WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}
