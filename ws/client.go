package ws

import (
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"

	"fyne-ws-app/alarm"
	"fyne-ws-app/db"
	"fyne-ws-app/worker"
)

type WSClient struct {
	ID          int
	IP          string
	Port        int
	IsConnected bool
	stopChan    chan struct{}
}

func (c *WSClient) Connect() {
	url := fmt.Sprintf("ws://%s:%d", c.IP, c.Port)
	for {
		select {
		case <-c.stopChan:
			log.Println("停止连接:", url)
			return
		default:
			conn, _, err := websocket.DefaultDialer.Dial(url, nil)
			if err != nil {
				c.IsConnected = false
				log.Println("连接失败:", err, "5秒后重试")
				time.Sleep(5 * time.Second)
				continue
			}
			c.IsConnected = true
			log.Println("WebSocket 已连接:", url)
			c.listen(conn)
		}
	}
}

func (c *WSClient) listen(conn *websocket.Conn) {
	defer conn.Close()
	for {
		select {
		case <-c.stopChan:
			c.IsConnected = false
			return
		default:
			_, msg, err := conn.ReadMessage()
			if err != nil {
				c.IsConnected = false
				log.Println("连接断开:", err)
				return
			}
			message := string(msg)
			worker.SubmitTask(func() {
				db.SaveAlarm(message)
				alarm.ShowPopup("告警", message)
				alarm.PlaySound()
			})
		}
	}
}

func (c *WSClient) Stop() {
	close(c.stopChan)
	c.IsConnected = false
}
