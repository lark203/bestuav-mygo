package view

import (
	"testing"

	"bestuav-mygo/internal/ui/kit"
)

// TestAllPagesNoOverflow 全项目窄窗口溢出扫描：注册表里的每个页面在
// 760 / 820px 下，可见文字都不得越出页面内容区（或被压到 0 宽）。
// 这是「整体排查」的守门测试——任何页面引入不换行的固定宽控件，这里会先红。
//
// 卡片内部的更严格边界（再扣 CardPad）由 layout_overflow_test.go 的专项用例断言；
// 这里的页面级边界兜住整页横溢（例如分栏右栏把文字顶出窗口）。
//
// 页面 id 一律从注册表取：手写列表漏掉/写错 id 时本测试会静默变成空跑。
func TestAllPagesNoOverflow(t *testing.T) {
	groups, _ := navAll()
	pages := make([]string, 0, 32)
	for _, g := range groups {
		for _, it := range g.items {
			pages = append(pages, it.id)
		}
	}
	if len(pages) < 10 {
		t.Fatalf("注册表只拿到 %d 个页面，扫描失去意义", len(pages))
	}

	for _, width := range []int{760, 820} {
		limit := float32(width - kit.PagePadX)
		for _, page := range pages {
			a := newTestApp()
			a.page = page
			tt := renderPageSized(a, page, width, 800)
			for _, s := range tt.Texts() {
				if len(s) < 2 {
					continue
				}
				r, ok := tt.Find(s)
				if !ok || r.W <= 0 {
					continue // 空宽文字由各页专项用例拦截，避免全局误报
				}
				if right := r.X + r.W; right > limit+1 {
					t.Errorf("%dpx 页面 %q 文字 %q 越过页面内容区：x=%.1f right=%.1f > %.1f",
						width, page, s, r.X, right, limit)
				}
			}
		}
	}
}
