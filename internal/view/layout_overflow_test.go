package view

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"bestuav-mygo/internal/ui/kit"
)

// 这些用例来自实机截图：卡片里的控件在窗口收窄时越过卡片内边界。
// 用 Tester 的可见文字坐标做回归断言——文字被压到 w=0 或推到卡片外都算失败。
//
// 卡片内边界 = 窗口宽 - 页面左右留白 - 卡片内边距（由 kit 的布局常量推出），
// 与实测的 Section 标题右边界一致。
func cardInnerRight(width int) float32 {
	return float32(width - kit.PagePadX - kit.CardPad)
}

func assertInsideCard(t *testing.T, tt *ui.Tester, width int, labels ...string) {
	t.Helper()
	right := cardInnerRight(width)
	for _, label := range labels {
		r, ok := tt.Find(label)
		if !ok || r.W <= 0 {
			t.Errorf("文字 %q 未渲染或被压到 0 宽", label)
			continue
		}
		if r.X+r.W > right+1 {
			t.Errorf("文字 %q 越过卡片内边界：right=%.1f > %.1f", label, r.X+r.W, right)
		}
	}
}

func TestCardControlsNeverOverflowNarrowWindow(t *testing.T) {
	cases := []struct {
		page   string
		width  int
		labels []string
	}{
		// 实机截图：色调 9 段在 820px 下「摩卡」被裁到卡片外。
		{"settings", 820, []string{"默认", "护眼绿", "摩卡"}},
		// 会议时间选择框被挤到窗口外（760px 下文字宽为 0）。
		{"crychic-datetime", 760, []string{"到期日", "提醒时间", "会议时间"}},
		{"crychic-datetime", 900, []string{"到期日", "提醒时间", "会议时间"}},
		// 「仅 PNG…」提示与输入/按钮同一行，窄窗口被顶出卡片。
		{"new-project", 760, []string{"仅 PNG，建议 1024×1024；留空用默认图标",
			"bestuav-foo（同时作目录名与 Go module 路径）"}},
		// 「交给系统」按钮越过卡片右边界。
		{"official-clipboard", 760, []string{"复制笔记", "粘贴", "交给系统"}},
		// 大文档工具条末尾的「重建文档」同样被 Spacer 顶出卡片。
		{"official-text-buffer", 760, []string{"跳转到行", "跳转", "重建文档"}},
	}
	for _, tc := range cases {
		a := newTestApp()
		a.page = tc.page
		if tc.page == "settings" {
			a.setSettingsGroup(settingsGroupGeneral)
		}
		tt := renderPageSized(a, tc.page, tc.width, 800)
		assertInsideCard(t, tt, tc.width, tc.labels...)
	}
}

// TestSplitEmptyHintWraps 分栏右栏的占位提示不能顶出页面内容区。
func TestSplitEmptyHintWraps(t *testing.T) {
	for _, width := range []int{760, 820} {
		a := newTestApp()
		a.page = "layout-split"
		tt := renderPageSized(a, "layout-split", width, 800)
		r, ok := tt.Find("从左侧选择一个项目，右侧展示详情")
		if !ok || r.W <= 0 {
			t.Fatalf("%dpx 分栏占位提示未渲染", width)
		}
		if right := r.X + r.W; right > float32(width-kit.PagePadX)+1 {
			t.Errorf("%dpx 分栏占位提示越界：right=%.1f", width, right)
		}
	}
}
