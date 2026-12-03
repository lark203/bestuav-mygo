package view

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"bestuav-mygo/internal/ui/kit"
)

// demoAirports 自动补全的候选机场。包级复用，避免每帧重新构造切片。
var demoAirports = []string{"北京大兴", "上海浦东", "深圳宝安", "成都双流", "杭州萧山", "广州白云"}

// nativeMoreDemoPage 补充演示 MyGo 原生的颜色选择器与自动补全输入框。
func (a *App) nativeMoreDemoPage(c *ui.Context, t *ui.Theme) {
	kit.Card(c, t, func() {
		kit.CardHeader(c, t, "颜色选择", "ui.ColorPicker：饱和度/亮度面板 + 色相/透明度滑块 + 十六进制输入 + 预设色", nil)
		demoRow(c, t, "标注颜色", "拖动滑块、输入十六进制值，或点下方预设色；右侧实时预览", func() {
			ui.ColorPicker(c, &a.demoColor).Label("标注颜色")
			ui.Column(c).Gap(12).Children(func() {
				ui.Box(c).Size(t.Space(20), t.Space(10)).Radius(t.Radius).Background(a.demoColor)
				ui.Text(c, fmt.Sprintf("#%02X%02X%02X", a.demoColor.R, a.demoColor.G, a.demoColor.B)).
					FontSize(t.FontSize - 1)
				ui.Text(c, "航线标注 / 告警等级都可用这个颜色").FontSize(t.FontSize - 2).TextColor(t.TextMuted)
			})
		})
	})

	kit.Card(c, t, func() {
		kit.CardHeader(c, t, "自动补全", "ui.Autocomplete：输入即筛选候选，方向键 + 回车选中", nil)
		demoRow(c, t, "起飞机场", "试试输入「浦」或「深」，候选按前缀优先排序", func() {
			ui.Autocomplete(c, &a.demoAirport, demoAirports).Label("起飞机场").Width(min(320, a.contentWidth(c)*0.6))
			ui.Text(c, fmt.Sprintf("当前值：%s", a.demoAirport)).TextColor(t.TextMuted)
		})
	})
}
