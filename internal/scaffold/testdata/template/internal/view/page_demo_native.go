package view

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"bestuav-mygo/internal/ui/kit"
)

// nativeWidgetsDemoPage 演示 MyGo 原生组件里此前演示页未覆盖的常用控件。
// 取值贴合无人机业务（电量、载重、机号、机队、飞行高度），既是控件目录也是用法示例。
func (a *App) nativeWidgetsDemoPage(c *ui.Context, t *ui.Theme) {
	kit.Card(c, t, func() {
		kit.CardHeader(c, t, "状态指示", "ui.Meter · ui.Progress：按阈值变色、确定性与不确定进度", nil)
		demoRow(c, t, "电量 / 载重 / 电机温度", "ui.Meter 超过 Warning、Critical 阈值自动换色", func() {
			ui.Meter(c, 78, 0, 100, &ui.MeterLevels{Warning: 80, Critical: 95}).Label("电量").Width(160)
			ui.Meter(c, 5.2, 0, 6, &ui.MeterLevels{Warning: 4.8, Critical: 5.6}).Label("载重").Width(160)
			ui.Meter(c, 97, 0, 100, &ui.MeterLevels{Warning: 80, Critical: 95}).Label("电机温度").Width(160)
		})
		demoRow(c, t, "同步进度", "ui.Progress 传负值时显示不确定进度", func() {
			ui.Progress(c, 0.65).Label("航线同步").Width(260)
			ui.Progress(c, -1).Label("等待任务").Width(80)
		})
	})

	kit.Card(c, t, func() {
		kit.CardHeader(c, t, "导航与标签", "ui.Breadcrumbs · ui.TokenField", nil)
		demoRow(c, t, "任务路径", "点击前几级面包屑切换层级；完整路径不参与点击", func() {
			path := []string{"工作台", "飞行任务", "航拍测绘", "任务详情"}
			if ui.Breadcrumbs(c, path, &a.demoCrumb).Label("任务路径").Changed() {
				// 组件已写好选中索引，这里只做边界兜底。
				if a.demoCrumb < 0 || a.demoCrumb >= len(path) {
					a.demoCrumb = len(path) - 1
				}
			}
			ui.Text(c, fmt.Sprintf("当前层级：%s", path[a.demoCrumb])).TextColor(t.TextMuted)
		})
		demoRow(c, t, "机号标签", "ui.TokenField：回车或逗号添加，点 × 移除，支持候选", func() {
			ui.TokenField(c, &a.demoTokens, []string{"UAV-001", "UAV-002", "UAV-007", "UAV-012", "UAV-015"}).
				Label("机号标签").Width(min(320, a.contentWidth(c)*0.6))
		})
	})

	kit.Card(c, t, func() {
		kit.CardHeader(c, t, "层级与区间", "ui.Tree · ui.RangeSlider", nil)
		demoRow(c, t, "机队层级", "ui.Tree + ui.TreeItem：展开箭头可点，也可键盘操作", func() {
			ui.Tree(c, func() {
				ui.TreeItem(c, "机队 · 华东", &a.demoFleetGroup, func() {
					ui.TreeItem(c, "测绘一组", &a.demoFleetTeam, func() {
						ui.TreeItem(c, "UAV-001", nil, nil)
						ui.TreeItem(c, "UAV-002", nil, nil)
					})
					ui.TreeItem(c, "巡检二组", nil, nil)
				})
				ui.TreeItem(c, "机队 · 华南", nil, nil)
			})
		})
		demoRow(c, t, "飞行高度区间", "ui.RangeSlider：双滑块，步长 10 米", func() {
			ui.RangeSlider(c, &a.demoAltLow, &a.demoAltHigh, 0, 500, 10).Label("飞行高度区间").Width(min(320, a.contentWidth(c)*0.6))
			ui.Text(c, fmt.Sprintf("%.0f – %.0f m", a.demoAltLow, a.demoAltHigh)).TextColor(t.TextMuted)
		})
	})
}
