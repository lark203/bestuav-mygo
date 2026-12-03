package view

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"bestuav-mygo/internal/ui/kit"
)

// 组合框候选。包级复用，避免每帧重新构造切片。
var (
	demoComboModels  = []string{"多旋翼", "固定翼", "复合翼", "无人直升机", "扑翼无人机"}
	demoComboPilots  = []string{"张伟", "李娜", "王强", "陈静", "赵磊"}
	demoComboTaskSel = []string{"待起飞", "飞行中", "已返航", "待检修", "已归档"}
)

// comboboxDemoPage 演示 MyGo 原生的可编辑下拉框 ui.Combobox。
func (a *App) comboboxDemoPage(c *ui.Context, t *ui.Theme) {
	kit.Card(c, t, func() {
		kit.CardHeader(c, t, "可编辑下拉", "ui.Combobox：输入即筛选候选，点箭头看全部；方向键 + 回车选中", nil)
		demoRow(c, t, "机型", "试试输入「翼」筛选，失焦时文本回到已选值", func() {
			ui.Combobox(c, &a.demoComboModel, demoComboModels).Label("机型").Width(240)
			ui.Text(c, fmt.Sprintf("当前机型：%s", a.demoComboModel)).TextColor(t.TextMuted)
		})
		demoRow(c, t, "飞手", "起始值与候选一致；也可输入候选之外的文本再回车", func() {
			ui.Combobox(c, &a.demoComboPilot, demoComboPilots).Label("飞手").Width(240)
			ui.Text(c, fmt.Sprintf("当前飞手：%s", a.demoComboPilot)).TextColor(t.TextMuted)
		})
		demoRow(c, t, "任务状态", "选中即改状态，右侧文字实时跟随", func() {
			ui.Combobox(c, &a.demoComboStatus, demoComboTaskSel).Label("任务状态").Width(240)
			ui.Text(c, fmt.Sprintf("当前状态：%s", a.demoComboStatus)).TextColor(t.TextMuted)
		})
	})
}
