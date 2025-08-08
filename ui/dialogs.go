package ui

import (
	"fyne-ws-app/types"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func ShowAddDialog(w fyne.Window, onAdd func(cfg types.WSConfig)) {
	ipEntry := widget.NewEntry()
	portEntry := widget.NewEntry()

	form := dialog.NewForm("添加 WebSocket 配置", "添加", "取消",
		[]*widget.FormItem{
			widget.NewFormItem("IP", ipEntry),
			widget.NewFormItem("端口", portEntry),
		},
		func(b bool) {
			if b {
				port, err := strconv.Atoi(portEntry.Text)
				if err != nil {
					dialog.ShowError(err, w)
					return
				}
				cfg := types.WSConfig{
					IP:   ipEntry.Text,
					Port: port,
				}
				onAdd(cfg)
			}
		}, w)

	form.Show()
}

func ShowEditDialog(w fyne.Window, cfg types.WSConfig, onSave func(newCfg types.WSConfig)) {
	ipEntry := widget.NewEntry()
	ipEntry.SetText(cfg.IP)
	portEntry := widget.NewEntry()
	portEntry.SetText(strconv.Itoa(cfg.Port))

	form := dialog.NewForm("编辑 WebSocket 配置", "保存", "取消",
		[]*widget.FormItem{
			widget.NewFormItem("IP", ipEntry),
			widget.NewFormItem("端口", portEntry),
		},
		func(b bool) {
			if b {
				port, err := strconv.Atoi(portEntry.Text)
				if err != nil {
					dialog.ShowError(err, w)
					return
				}
				newCfg := types.WSConfig{
					ID:   cfg.ID,
					IP:   ipEntry.Text,
					Port: port,
				}
				onSave(newCfg)
			}
		}, w)

	form.Show()
}

func ShowDeleteConfirm(w fyne.Window, cfg types.WSConfig, onDelete func()) {
	msg := "确定要删除此 WebSocket 配置吗？\n" + cfg.IP + ":" + strconv.Itoa(cfg.Port)
	dialog.NewConfirm("确认删除", msg, func(b bool) {
		if b {
			onDelete()
		}
	}, w).Show()
}
