package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 多宽度渲染：参照 bestuav-atlas 的 layout_test.go，验证页面在窄窗口里
// 组件不被裁切、Wrap 生效、栅格列数收敛。
//
// 历史 bug：设置页「色调」9 段用不换行的 ui.Segmented，800px 窗口下
// 「摩卡」被压到 w=0，700px 下后三段全部消失（见诊断记录）。
func renderPageSized(a *App, page string, w, h int) *ui.Tester {
	a.page = page
	tt := ui.NewTester(a.View, w, h)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	return tt
}

// TestSettingsToneNeverClipped 9 个色调在任何窗口宽度下都必须完整可见。
func TestSettingsToneNeverClipped(t *testing.T) {
	for _, w := range []int{1400, 1100, 900, 800, 700} {
		a := newTestApp()
		a.setSettingsGroup(settingsGroupGeneral)
		tt := renderPageSized(a, "settings", w, 760)
		for _, label := range []string{"默认", "护眼绿", "青瓷", "薰衣草", "摩卡"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Errorf("窗口 %d：找不到色调 %q", w, label)
				continue
			}
			if r.W < 10 || r.X < 0 || r.X+r.W > float32(w) {
				t.Errorf("窗口 %d：色调 %q 被裁切 x=%.1f w=%.1f", w, label, r.X, r.W)
			}
		}
	}
}

// TestSettingsThemeWraps 窄窗口下主题三行应换行：控件不再与标签同一行。
func TestSettingsThemeWraps(t *testing.T) {
	// 宽窄各用独立 App，避免复用已被渲染过的实例（Tester 各自持有渲染状态）。
	wideApp := newTestApp()
	wideApp.setSettingsGroup(settingsGroupGeneral)
	wide := renderPageSized(wideApp, "settings", 1400, 760)
	wLabel, okW1 := wide.Find("主题")
	wSeg, okW2 := wide.Find("跟随系统")
	if !okW1 || !okW2 {
		t.Fatalf("宽窗口找不到主题标签/控件: %v %v", okW1, okW2)
	}

	a := newTestApp()
	a.setSettingsGroup(settingsGroupGeneral)
	narrow := renderPageSized(a, "settings", 700, 760)
	nLabel, ok1 := narrow.Find("主题")
	nSeg, ok2 := narrow.Find("跟随系统")
	if !ok1 || !ok2 {
		t.Fatalf("窄窗口找不到主题标签/控件: %v %v", ok1, ok2)
	}
	if nSeg.Y <= nLabel.Y {
		t.Errorf("窄窗口应上下堆叠：标签 y=%.1f 控件 y=%.1f", nLabel.Y, nSeg.Y)
	}
	if wSeg.Y != wLabel.Y {
		t.Errorf("宽窗口应同一行：标签 y=%.1f 控件 y=%.1f", wLabel.Y, wSeg.Y)
	}
}

// TestHomeKPIsGridCollapses 首页四张 KPI 卡随窗口收敛列数：
// 宽窗口一行四张，窄窗口换行且每张都不越出内容区。
func TestHomeKPIsGridCollapses(t *testing.T) {
	labels := []string{"今日任务", "任务成功率", "有效授权", "平均耗时"}
	wide := renderPageSized(newTestApp(), "home-overview", 1400, 900)
	rects := make([]ui.Rect, 0, 4)
	for _, s := range labels {
		r, ok := wide.Find(s)
		if !ok {
			t.Fatalf("宽窗口找不到 KPI %q", s)
		}
		rects = append(rects, r)
	}
	for i := 1; i < len(rects); i++ {
		if rects[i].Y != rects[0].Y {
			t.Errorf("宽窗口四张 KPI 应同一行：%q y=%.1f，%q y=%.1f", labels[0], rects[0].Y, labels[i], rects[i].Y)
		}
	}

	narrow := renderPageSized(newTestApp(), "home-overview", 760, 900)
	for _, s := range labels {
		r, ok := narrow.Find(s)
		if !ok {
			t.Errorf("窄窗口找不到 KPI %q", s)
			continue
		}
		if r.X < 0 || r.X+r.W > 760 {
			t.Errorf("窄窗口 KPI %q 越界：x=%.1f w=%.1f", s, r.X, r.W)
		}
	}
}
