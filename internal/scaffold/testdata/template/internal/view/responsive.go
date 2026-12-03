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

// segmentedNaturalWidth 估算一组标签排成原生 Segmented 所需的宽度。
//
// 原生 Segmented 不换行，宽度不够时直接把尾部段压到 0（实测设置页「色调」
// 在 800px 窗口下「摩卡」消失）——所以必须在构建前判断。中文按字号计宽，
// ASCII 按 0.6 倍粗估，每段再加两侧内边距；宁可高估早一档换行，也不留半截。
func segmentedNaturalWidth(t *ui.Theme, labels []string) float32 {
	pad := 2 * t.Space(3)
	total := float32(0)
	for _, s := range labels {
		w := float32(0)
		for _, r := range s {
			if r > 127 {
				w += t.FontSize
			} else {
				w += t.FontSize * 0.6
			}
		}
		total += w + pad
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
	need := segmentedNaturalWidth(t, labels)
	if a.contentWidth(c)-reserve >= need {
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
