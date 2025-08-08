package types

// WSConfig 表示 WebSocket 配置
type WSConfig struct {
	ID   int
	IP   string
	Port int
	Note string
}

// WSConnection 表示运行时 WebSocket 连接状态
type WSConnection struct {
	Config    WSConfig
	IsRunning bool
}

// Alert 表示接收到的告警消息
type Alert struct {
	ID        int
	WSID      int // 对应 WSConfig 的 ID
	Message   string
	Timestamp string
}
