package client

import (
	"bytes"
	"fmt"
	"time"

	"Apanel/app/model"

	"golang.org/x/crypto/ssh"
)

type SSHClient interface {
	Connect(server *model.SSHServer) (*ssh.Client, error)
	RunCommand(client *ssh.Client, cmd string) (string, error)
}

type SSHClientImpl struct {
	timeout time.Duration
}

func NewSSHClient() SSHClient {
	return &SSHClientImpl{
		timeout: 10 * time.Second,
	}
}

func (c *SSHClientImpl) Connect(server *model.SSHServer) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User: server.User,
		Auth: []ssh.AuthMethod{
			ssh.Password(server.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         c.timeout,
	}

	addr := fmt.Sprintf("%s:%d", server.Host, server.Port)
	return ssh.Dial("tcp", addr, config)
}

func (c *SSHClientImpl) RunCommand(client *ssh.Client, cmd string) (string, error) {
	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	var stdout bytes.Buffer
	session.Stdout = &stdout
	err = session.Run(cmd)
	return stdout.String(), err
}
