package view

import (
	"testing"
	"time"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

// TestMygoCalendarZhDatesArePlainDigits 锁住中文日历的日期格渲染。
//
// CrychicUI 的 MiniCalendar 在中文 locale 下把日期写成「10日」，格子只有 Space(6)=24px
// 宽，两位数会换行成两行（约 37px 高），超出 Space(5.5)=22px 的格高后与下一行重叠。
// 页面已改用 MyGo 原生 ui.Calendar：日期格只显示纯数字（完整日期留给无障碍标签），
// 格子 Space(8)=32px 宽、Space(7)=28px 高，两位数单行显示。本测试防止依赖升级或
// 改回 CrychicUI 时把这个回归重新带回来。
func TestMygoCalendarZhDatesArePlainDigits(t *testing.T) {
	d := time.Date(2026, 12, 3, 0, 0, 0, 0, time.Local)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Calendar(c, &d)
	}, 420, 420)
	tt.SetLocale("zh-Hans")
	tt.SetDark(true)
	tt.Frame()

	cellH := ui.DarkTheme().Space(7)
	for _, day := range []string{"10", "11", "23", "31"} {
		r, ok := tt.Find(day)
		if !ok {
			t.Errorf("纯数字日期 %q 未渲染", day)
			continue
		}
		if r.H > cellH+1 {
			t.Errorf("日期 %q 高 %.1f 超过格高 %.1f：疑似换行重叠", day, r.H, cellH)
		}
	}
	for _, day := range []string{"10日", "11日", "31日"} {
		if _, ok := tt.Find(day); ok {
			t.Errorf("可见文本 %q 带「日」后缀：日历又回到了会换行的渲染", day)
		}
	}
}
