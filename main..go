package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"log"

	"fyne-ws-app/alarm"
	"fyne-ws-app/db"
	"fyne-ws-app/ui"
	"fyne-ws-app/utils"
	"fyne-ws-app/ws"
)

func main() {
	// 初始化数据库
	if err := db.InitDB(); err != nil {
		log.Fatal("初始化数据库失败:", err)
	}

	// 启动每日清理任务
	utils.StartDailyCleanup(db.DeleteOldAlarmData)

	// 启动 WebSocket 管理器
	manager := ws.NewManager()
	manager.StartAllConnections()

	// 创建 Fyne 应用
	a := app.New()
	w := a.NewWindow("WebSocket 告警客户端")
	alarm.SetWindow(w) // 告警弹窗绑定窗口

	// 主界面
	w.SetContent(ui.NewMainUI(manager))
	w.Resize(fyne.NewSize(800, 400))
	w.ShowAndRun()
}
