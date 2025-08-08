package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"fyne-ws-app/db"
	"fyne-ws-app/ws"
)

type wsItem struct {
	cfg    db.WSConfig
	status *widget.Label
	logs   *widget.Label
}

// BuildMainWindow 构建主窗口布局
func BuildMainWindow(win fyne.Window) fyne.CanvasObject {
	wsItems := make(map[int]*wsItem)

	// 左侧功能栏（20%）
	functionList := widget.NewList(
		func() int { return 1 },
		func() fyne.CanvasObject {
			return widget.NewLabel("功能1")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			obj.(*widget.Label).SetText("告警监控")
		},
	)

	leftPanel := container.NewVBox(
		widget.NewLabel("功能列表"),
		functionList,
	)

	// 中间 WS 配置列表（20%）
	wsList := widget.NewList(
		func() int { return len(db.GetAllWS()) },
		func() fyne.CanvasObject {
			return widget.NewLabel("ws item")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			cfg := db.GetAllWS()[id]
			obj.(*widget.Label).SetText(fmt.Sprintf("%s:%s", cfg.IP, cfg.Port))
		},
	)

	var selectedIndex int = -1
	wsList.OnSelected = func(id widget.ListItemID) {
		selectedIndex = id
	}

	addBtn := widget.NewButton("添加", func() {
		ShowAddWSDialog(win, func(cfg db.WSConfig) {
			err := db.InsertWSConfig(cfg)
			if err != nil {
				ShowErrorDialog(win, err.Error())
				return
			}
			wsList.Refresh()
		})
	})

	delBtn := widget.NewButton("删除", func() {
		if selectedIndex >= 0 {
			cfg := db.GetAllWS()[selectedIndex]
			ShowConfirmDeleteDialog(win, cfg, func() {
				db.DeleteWSConfig(cfg.ID)
				wsList.Refresh()
			})
		}
	})

	startBtn := widget.NewButton("启动", func() {
		if selectedIndex >= 0 {
			cfg := db.GetAllWS()[selectedIndex]
			item := &wsItem{
				cfg:    cfg,
				status: widget.NewLabel("连接中..."),
				logs:   widget.NewLabel(""),
			}
			wsItems[cfg.ID] = item
			go ws.Connect(cfg, func(msg string) {
				item.status.SetText("已连接")
				item.logs.SetText(msg)
			}, func(err error) {
				item.status.SetText("连接失败")
				item.logs.SetText(err.Error())
			})
			rightContent.Add(container.NewVBox(
				widget.NewLabel(fmt.Sprintf("连接：%s:%s", cfg.IP, cfg.Port)),
				item.status,
				item.logs,
			))
		}
	})

	stopBtn := widget.NewButton("停止", func() {
		if selectedIndex >= 0 {
			cfg := db.GetAllWS()[selectedIndex]
			ws.Stop(cfg)
			if item, ok := wsItems[cfg.ID]; ok {
				item.status.SetText("已断开")
			}
		}
	})

	midPanel := container.NewVBox(
		widget.NewLabel("WebSocket 配置"),
		wsList,
		addBtn,
		delBtn,
		startBtn,
		stopBtn,
	)

	// 最右侧内容：连接状态和告警信息（60%）
	rightContent = container.NewVBox(
		widget.NewLabel("连接状态与告警列表"),
	)

	// 三栏布局
	mainContent := container.NewHSplit(
		container.NewMax(leftPanel),
		container.NewHSplit(
			container.NewMax(midPanel),
			container.NewMax(rightContent),
		),
	)
	mainContent.Offset = 0.2
	mainContent.Children[1].(*container.Split).Offset = 0.25 // 中20%，右60%

	return mainContent
}

var rightContent *fyne.Container
