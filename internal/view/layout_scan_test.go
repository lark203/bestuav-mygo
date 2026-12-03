package view

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestAllPagesNoOverflow 全项目窄窗口溢出扫描：所有页面在 760px 下
// 可见文本不得越出窗口。这是「整体排查」的守门测试——任何新页面引入
// 不换行的固定宽控件，这里会先红。
//
// 历史 bug：设置页色调被裁到 w=0、license 页「复制」按钮在窄窗口消失。
func TestAllPagesNoOverflow(t *testing.T) {
	pages := []string{
		"home", "home-overview", "task", "gen-license", "newproject",
		"comp-buttons", "comp-inputs", "comp-table", "comp-card", "comp-tabs",
		"comp-native", "comp-native-more", "comp-combobox", "comp-tooltip",
		"fn-confetti", "fn-chart", "fn-todo", "fn-vlist", "fn-timeline",
		"settings", "layout-tabs", "layout-split", "clipboard", "notes",
		"markdown-chat", "loading", "code-editor", "pet",
	}
	const width = 760
	for _, page := range pages {
		a := newTestApp()
		a.page = page
		tt := ui.NewTester(a.View, width, 800)
		tt.Frame()
		for _, s := range tt.Texts() {
			if len(s) < 2 {
				continue
			}
			r, ok := tt.Find(s)
			if !ok {
				continue
			}
			if r.X < -1 || r.X+r.W > width+1 {
				t.Errorf("页面 %q 文本 %q 越界：x=%.1f w=%.1f right=%.1f", page, s, r.X, r.W, r.X+r.W)
			}
		}
	}
}
