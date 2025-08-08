package db

import (
	"database/sql"
	"time"

	"fyne-ws-app/types"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB(path string) error {
	var err error
	DB, err = sql.Open("sqlite3", path)
	if err != nil {
		return err
	}

	createWSConfig := `
	CREATE TABLE IF NOT EXISTS ws_config (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ip TEXT NOT NULL,
		port INTEGER NOT NULL,
		note TEXT
	);`

	createAlerts := `
	CREATE TABLE IF NOT EXISTS alerts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ws_id INTEGER,
		message TEXT,
		timestamp DATETIME
	);`

	if _, err = DB.Exec(createWSConfig); err != nil {
		return err
	}

	if _, err = DB.Exec(createAlerts); err != nil {
		return err
	}

	go deleteOldAlerts() // 启动自动清理协程

	return nil
}

// 获取所有 WebSocket 配置
func GetAllWS() ([]types.WSConfig, error) {
	rows, err := DB.Query("SELECT id, ip, port, note FROM ws_config")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []types.WSConfig
	for rows.Next() {
		var cfg types.WSConfig
		if err := rows.Scan(&cfg.ID, &cfg.IP, &cfg.Port, &cfg.Note); err != nil {
			return nil, err
		}
		result = append(result, cfg)
	}
	return result, nil
}

// 插入 WebSocket 配置
func InsertWSConfig(cfg types.WSConfig) error {
	_, err := DB.Exec("INSERT INTO ws_config (ip, port, note) VALUES (?, ?, ?)", cfg.IP, cfg.Port, cfg.Note)
	return err
}

// 删除 WebSocket 配置
func DeleteWSConfig(id int) error {
	_, err := DB.Exec("DELETE FROM ws_config WHERE id = ?", id)
	return err
}

// 存储告警记录
func InsertAlert(alert types.Alert) error {
	_, err := DB.Exec("INSERT INTO alerts (ws_id, message, timestamp) VALUES (?, ?, ?)", alert.WSID, alert.Message, alert.Timestamp)
	return err
}

// 查询某个 WS 的所有告警
func GetAlertsByWS(wsID int) ([]types.Alert, error) {
	rows, err := DB.Query("SELECT id, ws_id, message, timestamp FROM alerts WHERE ws_id = ? ORDER BY timestamp DESC", wsID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []types.Alert
	for rows.Next() {
		var alert types.Alert
		if err := rows.Scan(&alert.ID, &alert.WSID, &alert.Message, &alert.Timestamp); err != nil {
			return nil, err
		}
		result = append(result, alert)
	}
	return result, nil
}

// 自动删除 7 天前的告警
func deleteOldAlerts() {
	ticker := time.NewTicker(1 * time.Hour)
	for range ticker.C {
		threshold := time.Now().AddDate(0, 0, -7).Format("2006-01-02 15:04:05")
		DB.Exec("DELETE FROM alerts WHERE timestamp < ?", threshold)
	}
}
