package view

import (
	"github.com/egoist/mygo/ui"

	"bestuav-mygo/internal/ui/kit"
	"bestuav-mygo/internal/view/shell"
)

// 本文件是「页面跟着窗口伸缩」的统一入口（与 bestuav-atlas 同款范式）。
//
// 为什么不由页面各自算：内容区宽度 = 窗口 - 侧栏 - 页面左右留白，这个公式
// 全站只有一份；散落在页面里迟早会出现某个页面忘了减侧栏、在窄窗口里溢出。
// 页面只声明「这一格里我希望至少多宽、最多几列」，其余交给这里。

// contentWidth 内容区可用的逻辑宽度（DIP）。
//
// 保守估计：再减 8 DIP 给滚动条/边框，宁可早一档换行，也不要卡在临界点上
// 出现半截按钮。
func (a *App) contentWidth(c *ui.Context) float32 {
	w, _ := c.Size()
	side := float32(shell.ExpandedWidth)
	if a.sidebarCollapsed {
		side = shell.CollapsedWidth
	}
	return max(w-side-2*kit.PagePadX-8, 240)
}

// columnsFor 按「每格至少 min 宽」算出一行能放几列，夹在 1..maxCols。
//
// 例：卡片每张至少 260，窗口宽到能放 4 张时也只取 3 列（maxCols=3）。
func (a *App) columnsFor(c *ui.Context, minWidth float32, maxCols int) int {
	if maxCols < 1 {
		maxCols = 1
	}
	if minWidth <= 0 {
		return maxCols
	}
	n := int(a.contentWidth(c) / minWidth)
	if n < 1 {
		n = 1
	}
	if n > maxCols {
		n = maxCols
	}
	return n
}

// stacked 判断是否该把并排的两栏改成上下堆叠。
//
// 阈值是「内容区窄于 min」：例如 2:1 两栏，内容区窄于 700 时右栏
// 只剩两百出头，控件会挤在一起——这时堆叠比硬撑更好读。
func (a *App) stacked(c *ui.Context, min float32) bool {
	return a.contentWidth(c) < min
}

// cardInnerWidth 卡片内可用宽度。contentWidth 还含卡片左右 padding，
// 直接拿它判断会让控件顶到卡片边框外（实机截图里「交给系统」「摩卡」就是这样
// 越界的）——卡片里的控件必须再扣掉两侧 CardPad。
func (a *App) cardInnerWidth(c *ui.Context) float32 {
	return max(a.contentWidth(c)-2*kit.CardPad, 200)
}

// segmentedNaturalWidth 估算一组标签排成原生 Segmented 所需的宽度。
//
// 原生 Segmented 不换行，宽度不够时直接把尾部段压到 0（实测设置页「色调」
// 在 820px 窗口下「摩卡」被推到卡片外）——所以必须在构建前判断。
// 标签宽度用上下文的真实文本测量（字号随设置变化，按字符数估会低估），
// 再加上 MyGo 里每段的 Padding(上下 t.Space(1)、左右 t.Space(3))、
// Track 的 Padding(t.Space(0.5)) 与段间 Gap(t.Space(0.5))、外框 1px。
func segmentedNaturalWidth(c *ui.Context, t *ui.Theme, labels []string) float32 {
	total := t.Space(1) + 2 // Track 左右内边距 + 外框
	if len(labels) > 1 {
		total += t.Space(0.5) * float32(len(labels)-1)
	}
	for _, s := range labels {
		w, _ := c.MeasureText(0, ui.Span{Text: s, Size: t.FontSize})
		total += w + 2*t.Space(3)
	}
	return total
}

// responsiveSegmented 响应式分段控件：空间够用原生 Segmented（紧凑等分），
// 不够则换成可换行的按钮组（宽度不足自动换行，绝不隐藏选项）。
//
// reserve 是同一行里已被别的元素占用的宽度（如设置行的标签列），从内容区扣除。
// 选中态用 PrimaryButton 表示，点击直接写回 *selected——与本项目「帧末比对
// 绑定值再持久化」的机制兼容，不依赖 Changed()。
func (a *App) responsiveSegmented(c *ui.Context, t *ui.Theme, selected *int, label string, reserve float32, labels ...string) {
	need := segmentedNaturalWidth(c, t, labels)
	if a.cardInnerWidth(c)-reserve >= need {
		ui.Segmented(c, selected, labels...).Label(label)
		return
	}
	ui.Row(c).Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
		for i, s := range labels {
			b := ui.Button(c, s)
			if *selected == i {
				b = ui.PrimaryButton(c, s)
			}
			b.Label(label)
			if b.Clicked() {
				*selected = i
			}
		}
	})
}
