package view

import (
	"github.com/egoist/mygo/ui"

	"bestuav-mygo/internal/ui/icons"
	"bestuav-mygo/internal/ui/kit"
)

// tooltipDemoPage 演示 MyGo 原生的悬浮提示：Element.Tooltip 与自定义气泡 TooltipBase。
func (a *App) tooltipDemoPage(c *ui.Context, t *ui.Theme) {
	kit.Card(c, t, func() {
		kit.CardHeader(c, t, "基础提示", "Element.Tooltip：指针悬停或键盘聚焦时在元素上方显示，上方放不下则转到下方", nil)
		demoRow(c, t, "按钮提示", "把指针移到按钮上，或用 Tab 聚焦查看", func() {
			ui.Button(c, "起飞").Tooltip("下发起飞指令，需先完成航线校验")
			ui.Button(c, "返航").Tooltip("一键返航到起飞点")
			ui.Button(c, "检修").Tooltip("设备维护中暂不可用").Disabled(true)
		})
		demoRow(c, t, "图标按钮", "图标类操作用提示说明含义，别只靠图标猜测", func() {
			refresh := ui.Row(c).AlignItems(ui.Center).Justify(ui.Center).
				Width(28).Height(28).Radius(t.Radius).Tooltip("刷新机队状态")
			if refresh.Hovered() {
				refresh.Background(t.SurfaceHover)
			}
			refresh.Children(func() { ui.Icon(c, icons.Refresh).FontSize(16).TextColor(t.TextMuted) })

			bell := ui.Row(c).AlignItems(ui.Center).Justify(ui.Center).
				Width(28).Height(28).Radius(t.Radius).Tooltip("告警中心：3 条未读")
			if bell.Hovered() {
				bell.Background(t.SurfaceHover)
			}
			bell.Children(func() { ui.Icon(c, icons.Bell).FontSize(16).TextColor(t.TextMuted) })
		})
	})

	kit.Card(c, t, func() {
		kit.CardHeader(c, t, "自定义气泡", "ui.TooltipBase：自带锚点定位与无障碍语义，气泡内容可自行排版", nil)
		demoRow(c, t, "右侧气泡", "默认在上方居中；这里用 AttachTo 改到锚点右侧，避免遮挡地图", func() {
			b := ui.Button(c, "任务详情")
			ui.TooltipBase(c, b, func(tip ui.Element) {
				tip.AttachTo(b, ui.AnchorEnd, ui.AnchorStart).MarginStart(8)
				tip.Padding(8, 12).Radius(t.Radius).Border(1, t.Border).Background(t.Surface).TextColor(t.Text)
				tip.Children(func() {
					ui.Text(c, "航拍测绘 · 任务 #1042").Bold()
					ui.Text(c, "覆盖率 82% · 剩余 18 分钟").FontSize(t.FontSize - 2).TextColor(t.TextMuted)
				})
			})
			ui.Text(c, "悬停或聚焦按钮查看详情").TextColor(t.TextMuted)
		})
	})
}
