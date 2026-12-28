package processes

type ProcessInfo struct {
	PID           int32   `json:"pid"`
	Name          string  `json:"name"`
	User          string  `json:"user"`
	Status        string  `json:"status"`
	CPUPercent    float64 `json:"cpuPercent"`
	MemoryPercent float32 `json:"memoryPercent"`
	RSSBytes      uint64  `json:"rssBytes"`
	Threads       int32   `json:"threads"`
	Cmdline       string  `json:"cmdline"`
	Executable    string  `json:"executable"`
	UptimeSec     int64   `json:"uptimeSec"`
	IsCritical    bool    `json:"isCritical"`
	ServiceName   string  `json:"serviceName,omitempty"`
}
