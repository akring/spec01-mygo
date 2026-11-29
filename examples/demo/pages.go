package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// s holds every component's state.
var s = struct {
	clicks              map[string]int
	rocker, rockerV     int
	bold, italic, under bool
	align, page         int

	loop, shuffle     bool
	wifi, sound       bool
	plan, mode        int
	look, speed, dial int
	city              int
	fruit             string

	volume, gain, tone, mix float64
	copies                  float64
	wheel                   int
	dotX, dotY              int

	name, notes, code string
	due, set          time.Time

	tab, side, slide int
	open             []bool
	details          bool
	split            float32
	crumb            string

	dialog, danger, drawer, palette, popover bool
	wrap                                     bool
	rows                                     []bool
	track                                    int

	minutes  float64
	running  bool
	started  time.Time
	elapsed  time.Duration
	timerMod int
	chime    bool
}{
	clicks: map[string]int{}, page: 1,
	shuffle: true, sound: true, plan: 1, look: 1, dial: 1, city: 1,
	volume: 40, gain: 60, tone: 20, mix: 50, copies: 12, wheel: 5, dotX: 2, dotY: 2,
	name: "Studio monitor", code: "42",
	due:  time.Date(2026, 11, 29, 0, 0, 0, 0, time.Local),
	set:  time.Date(2026, 11, 29, 0, 0, 0, 0, time.Local),
	open: []bool{true}, split: 0.4, crumb: "Spec",
	wrap: true, rows: []bool{true, false, false}, track: 1,
	minutes: 25, chime: true,
}

func click(name string, clicked bool) {
	if clicked {
		s.clicks[name]++
		logEvent("点击 %s", name)
	}
}

func keysPage(c *ui.Context) {
	grid(c, func() {
		demo(c, "Button", "按下时键帽下沉 2px、底部厚度变薄；主键为主色，浅主色时字为深色；危险键为红色。音效：按下'咔'、抬起轻'嗒'，主键更低沉。", func() {
			ui.Row(c).Gap(12).GapY(16).Wrap().AlignItems(ui.Center).Children(func() {
				click("Cancel", hw.Button(c, "Cancel", hw.ButtonProps{}).Clicked())
				click("Save", hw.Button(c, "Save", hw.ButtonProps{Tone: hw.Primary}).Clicked())
				click("Delete", hw.Button(c, "Delete", hw.ButtonProps{Tone: hw.Danger}).Clicked())
				click("More", hw.Button(c, "", hw.ButtonProps{Round: true}).Clicked())
				click("Play", hw.Button(c, "", hw.ButtonProps{Round: true, Icon: hw.IconPlay}).Clicked())
			})
		}, func() string {
			return fmt.Sprintf("Cancel %d · Save %d · Delete %d · More %d · Play %d",
				s.clicks["Cancel"], s.clicks["Save"], s.clicks["Delete"], s.clicks["More"], s.clicks["Play"])
		})
		demo(c, "ButtonGroup", "一整块键帽分成几段，按住哪段哪段变暗。横向的前后两段按住不放会连续触发（约 0.4 秒后每 80 毫秒一次，每次一声'嗒'）。", func() {
			ui.Row(c).Gap(20).AlignItems(ui.Center).Children(func() {
				if i := hw.ButtonGroup(c, []hw.RockerPart{{Label: "Back", Icon: hw.IconChevronLeft, Repeat: true}, {Label: "Play", Icon: hw.IconPlay}, {Label: "Next", Icon: hw.IconChevronRight, Repeat: true}}, false, false); i >= 0 {
					s.rocker = i + 1
					s.clicks["rocker"]++
					logEvent("摇杆键 第 %d 段", i+1)
				}
				if i := hw.ButtonGroup(c, []hw.RockerPart{{Label: "Up", Icon: hw.IconPlus}, {Label: "Down", Icon: hw.IconMinus}}, true, true); i >= 0 {
					s.rockerV = i + 1
					logEvent("竖向摇杆 第 %d 段", i+1)
				}
			})
		}, func() string {
			return fmt.Sprintf("横向最后按的段 %d（共触发 %d 次）· 竖向 %d", s.rocker, s.clicks["rocker"], s.rockerV)
		})
		demo(c, "Toggle · Toolbar", "开着的键右上角指示灯亮主色；分隔线把两组隔开。", func() {
			hw.Toolbar(c, func() {
				for _, t := range []struct {
					l  string
					on *bool
				}{{"B", &s.bold}, {"I", &s.italic}, {"U", &s.under}} {
					if hw.Toggle(c, t.l, nil, t.on).Changed() {
						logEvent("%s → %s", t.l, yes(*t.on))
					}
				}
				hw.ToolbarSeparator(c)
				off := false
				if hw.Toggle(c, "Clear", hw.IconClose, &off).Changed() {
					s.bold, s.italic, s.under = false, false, false
					logEvent("清除格式")
				}
			})
		}, func() string { return fmt.Sprintf("B %s · I %s · U %s", yes(s.bold), yes(s.italic), yes(s.under)) })
		demo(c, "ToggleGroup", "一次只有一个键亮灯。", func() {
			old := s.align
			hw.ToggleGroup(c, []hw.ToggleOption{{Label: "Left", Icon: hw.IconAlignLeft}, {Label: "Center", Icon: hw.IconAlignCenter}, {Label: "Right", Icon: hw.IconAlignRight}}, &s.align)
			if s.align != old {
				logEvent("对齐 → %d", s.align)
			}
		}, func() string { return []string{"左对齐", "居中", "右对齐"}[s.align] })
		demo(c, "Pagination", "当前页是主色键；首页尾页之外用省略号；在首页时上一页键不可用。", func() {
			if hw.Pagination(c, &s.page, 12) {
				logEvent("页码 → %d", s.page)
			}
		}, func() string { return fmt.Sprintf("第 %d 页 / 共 12 页", max(1, s.page)) })
	})
}

func choicePage(c *ui.Context) {
	grid(c, func() {
		demo(c, "Checkbox", "未选中时深色键帽高出凹槽 11px；选中后落进凹槽、文字变暗。音效：按下锁住是轻'卡'声；再按弹起是'嗒'加弹簧声。", func() {
			ui.Row(c).Gap(14).FillWidth().Children(func() {
				ui.Column(c).Grow(1).Basis(0).Children(func() {
					if hw.Checkbox(c, "Loop", &s.loop).Changed() {
						logEvent("Loop → %s", yes(s.loop))
					}
				})
				ui.Column(c).Grow(1).Basis(0).Children(func() {
					if hw.Checkbox(c, "Shuffle", &s.shuffle).Changed() {
						logEvent("Shuffle → %s", yes(s.shuffle))
					}
				})
			})
		}, func() string { return fmt.Sprintf("Loop %s · Shuffle %s", yes(s.loop), yes(s.shuffle)) })
		demo(c, "Switch", "点击切换；也可以按住滑块左右拖动，跟手移动，松手停到较近的一侧。切换时有一声低沉的'咔'。", func() {
			ui.Row(c).Gap(40).Children(func() {
				if hw.Switch(c, "Wi-Fi", &s.wifi).Changed() {
					logEvent("Wi-Fi → %s", yes(s.wifi))
				}
				if hw.Switch(c, "Sound", &s.sound).Changed() {
					logEvent("Sound → %s", yes(s.sound))
				}
			})
		}, func() string { return fmt.Sprintf("Wi-Fi %s · Sound %s", yes(s.wifi), yes(s.sound)) })
		demo(c, "RadioGroup", "选中键的左上角指示灯亮主色；可用方向键切换。", func() {
			hw.RadioGroup(c, "Plan", []string{"Free", "Pro", "Team"}, &s.plan)
		}, func() string { return []string{"Free", "Pro", "Team"}[s.plan] })
		demo(c, "Segmented", "点击选段；也可以按住后左右拖动，浅色键跟手移动，经过的段依次选中并'嗒'一声，松手吸附到位。", func() {
			hw.Segmented(c, "Mode", []string{"Auto", "Manual", "Off"}, &s.mode)
		}, func() string { return []string{"Auto", "Manual", "Off"}[s.mode] })
		demo(c, "SlideSwitch", "点击档位；也可以按住拨杆或档位拖动，拨杆连续跟手，经过的档位依次选中并'嗒'一声。", func() {
			ui.Row(c).Gap(40).AlignItems(ui.Start).Children(func() {
				hw.SlideSwitch(c, "Look", []string{"Warm", "Neutral", "Cool"}, &s.look, false)
				hw.SlideSwitch(c, "Speed", []string{"Fast", "Mid", "Slow"}, &s.speed, true)
			})
		}, func() string {
			return fmt.Sprintf("横向 %s · 竖向 %s", []string{"Warm", "Neutral", "Cool"}[s.look], []string{"Fast", "Mid", "Slow"}[s.speed])
		})
		demo(c, "ModeDial", "点档位；也可以按住旋钮或档位绕圈拖动，指针转到最近的档位，每换一档'嗒'一声。", func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
				hw.ModeDial(c, "Effort", []string{"Low", "Med", "High", "Max"}, &s.dial, 0)
			})
		}, func() string { return []string{"Low", "Med", "High", "Max"}[s.dial] })
		demo(c, "Select", "上下拖动滚轮（跟手滚动），或点上下的选项；每过一行'嗒'一声。聚焦后可用方向键。", func() {
			hw.Select(c, "City", []string{"Berlin", "Paris", "Tokyo", "Lima", "Oslo", "Cairo"}, &s.city)
		}, func() string { return []string{"Berlin", "Paris", "Tokyo", "Lima", "Oslo", "Cairo"}[s.city] })
		demo(c, "Combobox", "输入时下拉黑屏只列出匹配项；高亮项前有块状光标；回车或点击选中。", func() {
			if hw.Combobox(c, "Fruit", []string{"Apple", "Apricot", "Banana", "Cherry", "Grape", "Mango"}, &s.fruit) {
				logEvent("选中 %s", s.fruit)
			}
		}, func() string { return fmt.Sprintf("值：%q", s.fruit) })
	})
}

func valuesPage(c *ui.Context) {
	grid(c, func() {
		demo(c, "Slider · Meter · Progress", "拖动推子，下方两条 LED 跟随亮起；每经过 1/20 量程'嗒'一声。", func() {
			hw.Slider(c, "Volume", &s.volume, hw.SliderProps{Max: 100, Step: 1})
			hw.Meter(c, "Level", float32(s.volume/100))
			hw.Progress(c, "Upload", float32(1-s.volume/100))
		}, func() string { return fmt.Sprintf("Volume %.0f", s.volume) })
		demo(c, "Knob", "上下拖动旋钮或用方向键；外圈刻度亮到当前值，每亮/灭一格'嗒'一声。", func() {
			ui.Row(c).Gap(28).Children(func() {
				hw.Knob(c, "Gain", &s.gain)
				hw.Knob(c, "Tone", &s.tone)
				hw.Knob(c, "Mix", &s.mix)
			})
		}, func() string { return fmt.Sprintf("Gain %.0f · Tone %.0f · Mix %.0f", s.gain, s.tone, s.mix) })
		demo(c, "Stepper", "减号和加号键改变数值，按住不放连续增减；到 0 时减号不可用。", func() {
			if hw.Stepper(c, "Copies", &s.copies, 0, 20, 1) {
				logEvent("份数 → %.0f", s.copies)
			}
		}, func() string { return fmt.Sprintf("%.0f", s.copies) })
		demo(c, "PageWheel", "左右拖动滚筒，数字跟手滚动，快速甩动松手会继续滚几页；每翻一页'嗒'一声；两侧圆键按住连续翻页。", func() {
			if hw.PageWheel(c, &s.wheel, 30) {
				logEvent("滚轮页码 → %d", s.wheel)
			}
		}, func() string { return fmt.Sprintf("第 %d 页 / 共 30 页", s.wheel) })
		demo(c, "DPad", "按哪个方向，十字键就朝哪边倾斜，按住不放连续移动；右边的点会移动。聚焦后可用方向键。", func() {
			ui.Row(c).Gap(30).AlignItems(ui.Center).Children(func() {
				switch hw.DPad(c, "Move") {
				case 'U':
					s.dotY = max(0, s.dotY-1)
				case 'D':
					s.dotY = min(4, s.dotY+1)
				case 'L':
					s.dotX = max(0, s.dotX-1)
				case 'R':
					s.dotX = min(4, s.dotX+1)
				}
				tk := theme.TokensOf(c)
				hw.Lcd(c, hw.LcdProps{Tag: "Position"}, func() {
					ui.Box(c).Size(5*14, 5*14).Draw(func(p *ui.Painter, r ui.Rect) {
						for y := range 5 {
							for x := range 5 {
								rc := ui.Rect{X: r.X + float32(x)*14 + 3, Y: r.Y + float32(y)*14 + 3, W: 8, H: 8}
								col := tk.LCDPrint.Alpha(0.08)
								if x == s.dotX && y == s.dotY {
									col = tk.LCDPrint
								}
								p.Fill(rc, col, 1)
							}
						}
					})
				}).Width(110)
			})
		}, func() string { return fmt.Sprintf("x %d · y %d", s.dotX, s.dotY) })
	})
}

func inputPage(c *ui.Context) {
	grid(c, func() {
		demo(c, "TextField", "黑色玻璃输入框；打字有键盘声：普通键'嗒'、空格更低沉、回车和删除更重，抬键时轻响，按住重复只有细'嗒'。", func() {
			hw.TextField(c, "Name", &s.name)
		}, func() string { return fmt.Sprintf("%q", s.name) })
		demo(c, "TextArea", "多行输入，回车换行，高度随内容增长。", func() {
			hw.TextArea(c, "Notes", &s.notes, "Write something")
		}, func() string {
			return fmt.Sprintf("%d 个字符 · %d 行", len([]rune(s.notes)), strings.Count(s.notes, "\n")+1)
		})
		demo(c, "OTP", "点击后输入，每格一个字符；当前格有主色描边；超过 6 位不再接受。", func() {
			hw.OTP(c, "Code", &s.code, 6)
		}, func() string { return fmt.Sprintf("%q（%d/6）", s.code, len(s.code)) })
		demo(c, "DatePicker", "点日历图标弹出日期设定面板，改动后输入框里的日期同步。", func() {
			if hw.DatePicker(c, "Due", &s.due) {
				logEvent("截止日期 → %s", s.due.Format("2006-01-02"))
			}
		}, func() string { return s.due.Format("2006-01-02 Monday") })
		demo(c, "DateSetter", "点年/月/日选择要改的字段（亮起）；绕拨轮拖动或按方向键改值；中间 SET 键切到下一字段；月历中当天亮。", func() {
			hw.DateSetter(c, "Date", &s.set)
		}, func() string { return s.set.Format("2006-01-02 Monday") })
	})
}

func screensPage(c *ui.Context) {
	now := c.Now()
	c.After(time.Second - time.Duration(now.Nanosecond()))
	grid(c, func() {
		demo(c, "Lcd · LcdDigits", "灰色反光屏；数字背后能淡淡看到未点亮的 8；三种尺寸。实时时钟每秒更新。", func() {
			hw.Lcd(c, hw.LcdProps{Tag: "Time", Size: hw.Large}, func() { hw.LcdDigits(c, now.Format("15:04:05"), "") })
			ui.Row(c).Gap(12).Children(func() {
				hw.Lcd(c, hw.LcdProps{Tag: "Date"}, func() { hw.LcdDigits(c, now.Format("01-02"), "") })
				hw.Lcd(c, hw.LcdProps{Tag: "Sec", Size: hw.Small}, func() { hw.LcdDigits(c, now.Format("05"), "") })
			})
		}, nil)
		demo(c, "BarGraph", "黑屏上分段 LED，亮段有辉光，未亮段淡淡可见；电平随时间变化。", func() {
			t := float64(now.UnixMilli()) / 1000
			vals := make([]float32, 12)
			for i := range vals {
				vals[i] = float32(0.5 + 0.45*math.Sin(t*1.3+float64(i)*0.7))
			}
			hw.BarGraph(c, vals, 18)
		}, nil)
		demo(c, "Display", "粗黑边框里的屏幕，左上有反光；下方印标签。", func() {
			hw.Display(c, "Preview", 16.0/9, func() {
				ui.Column(c).Fill().Center().Gap(6).Children(func() {
					ui.Text(c, now.Format("15:04")).FontSize(40).FontWeight(200)
					ui.Text(c, "SPEC-01").FontSize(10).LetterSpacing(2).TextColor(ui.RGBA(255, 255, 255, 0.5))
				})
			})
		}, nil)
		demo(c, "CodeBlock", "行号、关键字/字符串/注释着色；点右侧小标签复制代码。", func() {
			if hw.CodeBlock(c, "Go", "// Apply the skin once per frame.\nfunc view(c *ui.Context) {\n\tcfg.Apply(c)\n\thw.Button(c, \"Save\", hw.ButtonProps{Tone: hw.Primary})\n}").Changed() {
				logEvent("代码已复制")
				c.AddToast(ui.Toast{Title: "Copied", Description: "代码已复制到剪贴板"})
			}
		}, nil)
		demo(c, "ItemList", "灰色 LCD 上的表格；选中行两端有短横线、文字加粗，并显示 40% 的进度底色。", func() {
			rows := [][]string{{"alpha.wav", "2 MB", "0:31"}, {"beta.wav", "5 MB", "1:12"}, {"gamma.wav", "1 MB", "0:08"}, {"delta.wav", "3 MB", "0:47"}}
			hw.ItemList(c, "Tracks", []hw.ListColumn{{Label: "Name"}, {Label: "Size", Width: 60, End: true}, {Label: "Time", Width: 50, End: true}},
				len(rows), func(r, i int) string { return rows[r][i] }, &s.track, 0.4)
		}, func() string { return fmt.Sprintf("选中第 %d 行", s.track+1) })
	})
}

func layoutPage(c *ui.Context) {
	grid(c, func() {
		demo(c, "Alert", "印刷式括号框，标题旁有状态灯：信息蓝、成功绿、警告黄、危险红、中性灰。", func() {
			hw.Alert(c, hw.Info, "Update ready", "Version 2.1 installs on restart.")
			hw.Alert(c, hw.Success, "Saved", "All changes are stored.")
			hw.Alert(c, hw.Warning, "Low battery", "Plug in soon.")
			hw.Alert(c, hw.Alarm, "Disk full", "Free some space to keep recording.")
			hw.Alert(c, hw.Neutral, "Note", "Neutral tone.")
		}, nil)
		demo(c, "Badge · Separator", "凸起小标签，左侧色条有辉光（中性无辉光）。", func() {
			ui.Row(c).Gap(8).Wrap().Children(func() {
				hw.Badge(c, "Neutral", hw.Neutral)
				hw.Badge(c, "Info", hw.Info)
				hw.Badge(c, "Success", hw.Success)
				hw.Badge(c, "Warning", hw.Warning)
				hw.Badge(c, "Danger", hw.Alarm)
			})
			hw.Separator(c)
		}, nil)
		demo(c, "Avatar", "点阵图案由名字决定、左右对称；改名字图案会变。三种尺寸。", func() {
			hw.TextField(c, "Name", &s.name)
			ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
				hw.Avatar(c, s.name, hw.Small)
				hw.Avatar(c, s.name, hw.Medium)
				hw.Avatar(c, s.name, hw.Large)
			})
		}, nil)
		demo(c, "Feed", "每行：头像、加粗的人名和动作、右侧灰色时间。", func() {
			hw.Feed(c, []hw.FeedItem{{Who: "Ada", What: "pushed to main", When: "2m"}, {Who: "Lin", What: "opened a review", When: "1h"}, {Who: "Grace", What: "merged #42", When: "3h"}})
		}, nil)
		demo(c, "Fieldset · Breadcrumb", "括号框中间印标题；面包屑最后一项亮灯，前面的可点。", func() {
			hw.Fieldset(c, "Output", func() {
				if i := hw.Breadcrumb(c, []string{"Home", "Projects", s.crumb}); i >= 0 {
					logEvent("面包屑 → %d", i)
				}
			})
		}, nil)
		demo(c, "Skeleton", "加载占位：方块和逐行变短的条。", func() {
			hw.Skeleton(c, 3)
		}, nil)
		demo(c, "Label · Value · Caption", "三种印刷文字：8px 标签、10px 灰色读数、10px 标题。", func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
				hw.Label(c, "Label")
				hw.Value(c, "Value 42")
				hw.Caption(c, "Caption")
			})
		}, nil)
	})
}

func navPage(c *ui.Context) {
	grid(c, func() {
		demo(c, "Tabs", "选中的键被按进凹槽、键帽上的灯亮；未选中的键凸起；下方显示对应页面。", func() {
			hw.Tabs(c, []string{"Overview", "Usage", "Rules"}, &s.tab, func(i int) {
				ui.Text(c, []string{"概览页的内容。", "用量页的内容。", "规则页的内容。"}[i])
			})
		}, func() string { return fmt.Sprintf("第 %d 个标签", s.tab+1) })
		demo(c, "SideTabs", "侧边拨杆滑到选中项；右侧面板内容随之切换。", func() {
			hw.SideTabs(c, []string{"One", "Two", "Three"}, &s.side, func(i int) {
				ui.Text(c, fmt.Sprintf("面板 %d", i+1))
			})
		}, func() string { return fmt.Sprintf("第 %d 项", s.side+1) })
		demo(c, "Navbar", "本 app 顶部就是 Navbar：当前页灯亮，其余灰灯；悬停时文字变深。", func() {
			ui.Text(c, "见窗口顶部。").TextColor(theme.TokensOf(c).Dim)
		}, func() string { return pages[current].name })
		demo(c, "Accordion · Collapsible", "点标题展开/收起，带高度动画；展开时右侧灯亮；内容在凹陷面板里。", func() {
			hw.Accordion(c, []hw.AccordionItem{
				{Label: "General", Body: func() { ui.Text(c, "常规设置。") }},
				{Label: "Advanced", Body: func() { ui.Text(c, "高级设置。") }},
				{Label: "About", Body: func() { ui.Text(c, "SPEC-01 for MyGo.") }},
			}, &s.open)
			hw.Collapsible(c, "Details", &s.details, func() { ui.Text(c, "折叠的详情。") })
		}, func() string { return fmt.Sprintf("展开：%s · Details %s", list(s.open), yes(s.details)) })
		demo(c, "ScrollArea", "内容超出时可滚动，滚动条为主色细条。", func() {
			hw.ScrollArea(c, 150, func() {
				for i := 1; i <= 20; i++ {
					hw.ScrollRow(c, fmt.Sprintf("Row %d", i))
				}
			})
		}, nil)
		demo(c, "Resizable", "拖动中间手柄改变两侧宽度（20%–80%），每 5% '嗒'一声；聚焦后可用左右键。", func() {
			hw.Resizable(c, &s.split, func() { hw.PanelLabel(c, "Left") }, func() { hw.PanelLabel(c, "Right") })
		}, func() string { return fmt.Sprintf("左 %.0f%% · 右 %.0f%%", s.split*100, (1-s.split)*100) })
		demo(c, "Carousel", "两侧圆键或圆点切换；也可以在屏幕上左右滑动，内容跟手，拖过 1/3 或快速甩动就翻页。", func() {
			hw.Carousel(c, 4, &s.slide, func(i int) { hw.SlideText(c, []string{"Slide A", "Slide B", "Slide C", "Slide D"}[i]) })
		}, func() string { return fmt.Sprintf("第 %d 张", s.slide+1) })
	})
}

func overlayPage(c *ui.Context) {
	grid(c, func() {
		demo(c, "Dialog", "背景变成磨砂；黑屏上有标题、指示灯和闪烁的块状光标；点外面或按 Esc 取消。", func() {
			ui.Row(c).Gap(10).Children(func() {
				if hw.Button(c, "Open dialog", hw.ButtonProps{}).Clicked() {
					s.dialog = true
				}
				if hw.Button(c, "Danger dialog", hw.ButtonProps{}).Clicked() {
					s.danger = true
				}
			})
		}, func() string {
			return fmt.Sprintf("确认 %d · 取消 %d", s.clicks["dialog-ok"], s.clicks["dialog-cancel"])
		})
		demo(c, "Popover", "从按钮下方弹出灰色 LCD 面板；点外面关闭。", func() {
			b := hw.Button(c, "Share", hw.ButtonProps{})
			if b.Clicked() {
				s.popover = !s.popover
			}
			hw.Popover(c, b, &s.popover, 300, hw.PopoverProps{Title: "Share", Description: "Anyone with the link can view.", Actions: func() {
				if hw.Button(c, "Copy link", hw.ButtonProps{Tone: hw.Primary}).Height(32).Clicked() {
					s.popover = false
					logEvent("复制链接")
				}
			}})
		}, func() string { return "打开：" + yes(s.popover) })
		demo(c, "Menu · ContextMenu", "圆键弹出菜单；虚线区域右键弹出菜单；悬停项为深色反白。", func() {
			if i := hw.Menu(c, "More", []string{"Rename", "Duplicate", "Archive"}); i >= 0 {
				logEvent("菜单 → %s", []string{"Rename", "Duplicate", "Archive"}[i])
			}
			if i := hw.ContextMenu(c, "在这里右键", []string{"Copy", "Paste", "Delete"}); i >= 0 {
				logEvent("右键菜单 → %s", []string{"Copy", "Paste", "Delete"}[i])
			}
		}, nil)
		demo(c, "Menubar", "打开的菜单键被按下；Wrap 是可勾选项（左侧圆点）。", func() {
			if m, i := hw.Menubar(c, []hw.MenubarMenu{
				{Label: "File", Items: []hw.MenuItem{{Label: "New"}, {Label: "Open"}, {Label: "Save"}}},
				{Label: "Edit", Items: []hw.MenuItem{{Label: "Undo"}, {Label: "Wrap", Checked: &s.wrap}}},
				{Label: "View", Items: []hw.MenuItem{{Label: "Zoom in"}, {Label: "Zoom out"}}},
			}); m >= 0 {
				logEvent("菜单栏 → %d/%d", m+1, i+1)
			}
		}, func() string { return "Wrap " + yes(s.wrap) })
		demo(c, "Tooltip · HoverCard", "悬停按钮约 0.6 秒出现小 LCD 提示；悬停 @ada 出现个人卡片。", func() {
			ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
				hw.Tooltip(c, hw.Button(c, "B", hw.ButtonProps{}), "Bold")
				hw.Tooltip(c, hw.Button(c, "I", hw.ButtonProps{}), "Italic")
				a := ui.Text(c, "@ada").Underline().Focusable().TextColor(theme.TokensOf(c).KeyInk)
				hw.HoverCard(c, a, 268, func() { hw.ProfileCard(c, "Ada Lovelace", "Wrote the first program.", "@ada · online") })
			})
		}, nil)
		demo(c, "Toaster", "窗口底部弹出 LCD 通知，约 4 秒后消失；悬停时暂停；Undo 键执行动作。", func() {
			if hw.Button(c, "Show toast", hw.ButtonProps{}).Clicked() {
				c.AddToast(ui.Toast{Title: "Saved", Description: "Your changes are stored.", Action: "Undo",
					OnAction: func() { logEvent("通知 → Undo") }})
			}
		}, nil)
		demo(c, "Drawer", "从窗口底部升起的面板；按住面板往下拖会跟手下移，拖过 1/3 或快速下甩就关闭。打开时有'噗'一声。", func() {
			if hw.Button(c, "Open drawer", hw.ButtonProps{}).Clicked() {
				s.drawer = true
			}
		}, nil)
		demo(c, "CommandPalette", "终端样式黑屏，输入即过滤；第一项默认高亮，回车执行。", func() {
			if hw.CommandTrigger(c, "Search…", "⌘K").Clicked() {
				s.palette = true
			}
		}, nil)
	})
	switch hw.Dialog(c, &s.dialog, hw.DialogProps{Title: "Save changes?", Description: "Your edits will be kept.", Confirm: "Save"}) {
	case 1:
		click("dialog-ok", true)
	case -1:
		click("dialog-cancel", true)
	}
	switch hw.Dialog(c, &s.danger, hw.DialogProps{Title: "Delete track?", Description: "This cannot be undone.", Confirm: "Delete", Danger: true}) {
	case 1:
		click("dialog-ok", true)
	case -1:
		click("dialog-cancel", true)
	}
	if a := hw.Drawer(c, &s.drawer, hw.DrawerProps{Title: "Filters", Description: "Narrow the list.", Body: func() {
		hw.Segmented(c, "Sort", []string{"Name", "Date", "Size"}, &s.mode)
	}}); a != 0 {
		logEvent("抽屉 → %d", a)
	}
	if i := hw.CommandPalette(c, &s.palette, []string{"New file", "Open recent", "Settings", "Toggle theme", "Quit"}); i >= 0 {
		logEvent("命令 → %d", i+1)
		if i == 3 {
			keyIndex = (keyIndex + 1) % len(keyColors)
		}
	}
}

func dataPage(c *ui.Context) {
	rows := [][]string{{"api", "Ready", "main", "2h"}, {"web", "Building", "dev", "5m"}, {"docs", "Error", "fix/links", "1d"}}
	demo(c, "DataTable", "表头勾选键全选/全不选；每行勾选键亮灯、行底色变为主色淡色；状态列用徽章。", func() {
		// On a phone the table keeps its width and scrolls sideways.
		wide(c, 560, func() {
			hw.DataTable(c, []hw.TableColumn{{Width: 46}, {Label: "Deployment", Strong: true}, {Label: "Status"}, {Label: "Branch"}, {Label: "Age", Muted: true, Width: 80}},
				len(rows), func(r, i int) {
					switch i {
					case 0:
					case 2:
						tone := map[string]hw.BadgeTone{"Ready": hw.Success, "Building": hw.Warning, "Error": hw.Alarm}[rows[r][1]]
						hw.Badge(c, rows[r][1], tone)
					default:
						ui.Text(c, rows[r][map[int]int{1: 0, 3: 2, 4: 3}[i]])
					}
				}, &s.rows)
		})
	}, func() string { return "选中：" + list(s.rows) })
}

func devicePage(c *ui.Context) {
	if s.running {
		c.After(250 * time.Millisecond)
	}
	left := time.Duration(s.minutes*float64(time.Minute)) - s.elapsed
	if s.running {
		left -= c.Now().Sub(s.started)
	}
	if left <= 0 && s.running {
		s.running, s.elapsed = false, 0
		logEvent("计时结束")
		c.AddToast(ui.Toast{Title: "Time's up", Description: "计时结束。"})
		left = time.Duration(s.minutes * float64(time.Minute))
	}
	secs := int(math.Ceil(left.Seconds()))
	// On a phone the device takes the screen's width, its card under it.
	row := ui.Row(c).FillWidth().Gap(28).AlignItems(ui.Start)
	width := float32(440)
	if compact {
		w, _ := c.Size()
		row.Column().Gap(20)
		width = min(width, w-2*margin())
	}
	row.Children(func() {
		hw.Device(c, hw.DeviceProps{Model: "TM-1", Name: "Timer", Width: width, Off: !s.running}, func() {
			hw.Lcd(c, hw.LcdProps{Tag: []string{"Focus", "Break", "Long"}[s.timerMod], Size: hw.Large}, func() {
				hw.LcdDigits(c, fmt.Sprintf("%02d:%02d", secs/60, secs%60), "")
			})
			ui.Row(c).FillWidth().Gap(16).AlignItems(ui.End).Children(func() {
				ui.Column(c).Grow(1).Children(func() {
					old := s.timerMod
					hw.SlideSwitch(c, "Mode", []string{"Focus", "Break", "Long"}, &s.timerMod, false)
					if s.timerMod != old {
						s.minutes = []float64{25, 5, 15}[s.timerMod]
						s.running, s.elapsed = false, 0
					}
				})
				old := s.minutes
				hw.Knob(c, "Minutes", &s.minutes)
				s.minutes = max(1, math.Round(s.minutes))
				if s.minutes != old && !s.running {
					s.elapsed = 0
				}
			})
			ui.Row(c).FillWidth().Gap(10).Children(func() {
				ui.Column(c).Grow(1).Basis(0).Children(func() { hw.Checkbox(c, "Loop", &s.loop) })
				ui.Column(c).Grow(1).Basis(0).Children(func() { hw.Checkbox(c, "Chime", &s.chime) })
			})
			ui.Row(c).FillWidth().Gap(10).Children(func() {
				if hw.Button(c, "Reset", hw.ButtonProps{}).Grow(1).Basis(0).Clicked() {
					s.running, s.elapsed = false, 0
					logEvent("计时器重置")
				}
				label := "Start"
				if s.running {
					label = "Pause"
				}
				if hw.Button(c, label, hw.ButtonProps{Tone: hw.Primary}).Grow(1).Basis(0).Clicked() {
					if s.running {
						s.elapsed += c.Now().Sub(s.started)
					} else {
						s.started = c.Now()
					}
					s.running = !s.running
					logEvent("计时器 → %s", label)
				}
			})
		})
		ui.Column(c).Grow(1).FillWidth().Children(func() {
			demo(c, "Device", "整机由组件拼成：铭牌电源灯在运行时亮；旋钮设分钟；模式拨杆切换预设；Start 开始倒计时，结束时弹出通知。", func() {
				total := s.minutes * 60
				hw.Meter(c, "Progress", float32(1-float64(secs)/total))
			}, func() string {
				state := "停止"
				if s.running {
					state = "运行中"
				}
				return fmt.Sprintf("%s · 剩余 %d 秒", state, secs)
			})
		})
	})
}
