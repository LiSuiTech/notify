package ws

import (
	"sync"

	"fyne-ws-app/db"
)

type WSStatus struct {
	ID     int
	IP     string
	Port   int
	Status string
}

type Manager struct {
	mu      sync.Mutex
	clients map[int]*WSClient
}

func NewManager() *Manager {
	return &Manager{
		clients: make(map[int]*WSClient),
	}
}

func (m *Manager) StartAllConnections() {
	configs, _ := db.GetAllConfigs()
	for _, cfg := range configs {
		m.AddClient(cfg)
		m.StartClient(cfg.ID)
	}
}

func (m *Manager) AddClient(cfg db.WSConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clients[cfg.ID] = &WSClient{
		ID:       cfg.ID,
		IP:       cfg.IP,
		Port:     cfg.Port,
		stopChan: make(chan struct{}),
	}
}

func (m *Manager) StartClient(id int) {
	m.mu.Lock()
	client, ok := m.clients[id]
	m.mu.Unlock()
	if ok && !client.IsConnected {
		client.stopChan = make(chan struct{}) // 重置停止通道
		go client.Connect()
	}
}

func (m *Manager) StopClient(id int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if client, ok := m.clients[id]; ok {
		client.Stop()
	}
}

func (m *Manager) RemoveClient(id int) {
	m.StopClient(id)
	m.mu.Lock()
	delete(m.clients, id)
	m.mu.Unlock()
}

func (m *Manager) GetStatusList() []WSStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	var list []WSStatus
	for id, client := range m.clients {
		status := "未连接"
		if client.IsConnected {
			status = "已连接"
		}
		list = append(list, WSStatus{
			ID:     id,
			IP:     client.IP,
			Port:   client.Port,
			Status: status,
		})
	}
	return list
}
