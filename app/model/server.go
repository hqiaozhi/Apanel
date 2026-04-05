package model

type SSHServer struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	User      string `json:"user"`
	Password  string `json:"password"`
	Status    string `json:"status"`
	LastCheck string `json:"lastCheck"`
}

type ServerStats struct {
	CPUPercent  string `json:"cpuPercent"`
	MemUsed     string `json:"memUsed"`
	MemTotal    string `json:"memTotal"`
	MemPercent  string `json:"memPercent"`
	DiskUsed    string `json:"diskUsed"`
	DiskTotal   string `json:"diskTotal"`
	DiskPercent string `json:"diskPercent"`
	LoadAvg     string `json:"loadAvg"`
	Uptime      string `json:"uptime"`
	NetRX       string `json:"netRx"`
	NetTX       string `json:"netTx"`
}

type ServerDetail struct {
	Server *SSHServer   `json:"server"`
	Stats  *ServerStats `json:"stats"`
	Error  string       `json:"error"`
}
