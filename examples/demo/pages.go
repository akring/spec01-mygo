package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// st holds every component's state.
var st = struct {
	clicks              map[string]*ui.Signal[int]
	rocker, rockerV     *ui.Signal[int]
	bold, italic, under *ui.Signal[bool]
	align, page         *ui.Signal[int]

	loop, shuffle     *ui.Signal[bool]
	wifi, sound       *ui.Signal[bool]
	plan, mode        *ui.Signal[int]
	look, speed, dial *ui.Signal[int]
	city              *ui.Signal[int]
	fruit             *ui.Signal[string]

	volume, gain, tone, mix *ui.Signal[float64]
	copies                  *ui.Signal[float64]
	wheel                   *ui.Signal[int]
	dotX, dotY              *ui.Signal[int]

	name, notes, code *ui.Signal[string]
	due, set          *ui.Signal[time.Time]

	tab, side, slide *ui.Signal[int]
	open             []*ui.Signal[bool]
	details          *ui.Signal[bool]
	split            *ui.Signal[float32]
	crumb            string

	dialog, danger, drawer, palette, popover *ui.Signal[bool]
	wrap                                     *ui.Signal[bool]
	rows                                     *ui.Set[int]
	track                                    *ui.Signal[int]

	minutes  *ui.Signal[float64]
	running  *ui.Signal[bool]
	started  time.Time
	elapsed  *ui.Signal[time.Duration]
	timerMod *ui.Signal[int]
	chime    *ui.Signal[bool]
}{
	clicks: map[string]*ui.Signal[int]{
		"Cancel":        ui.NewSignal(0),
		"Save":          ui.NewSignal(0),
		"Delete":        ui.NewSignal(0),
		"More":          ui.NewSignal(0),
		"Play":          ui.NewSignal(0),
		"rocker":        ui.NewSignal(0),
		"dialog-ok":     ui.NewSignal(0),
		"dialog-cancel": ui.NewSignal(0),
	},
	rocker: ui.NewSignal(0), rockerV: ui.NewSignal(0),
	bold: ui.NewSignal(false), italic: ui.NewSignal(false), under: ui.NewSignal(false),
	align: ui.NewSignal(0), page: ui.NewSignal(1),

	loop: ui.NewSignal(false), shuffle: ui.NewSignal(true),
	wifi: ui.NewSignal(false), sound: ui.NewSignal(true),
	plan: ui.NewSignal(1), mode: ui.NewSignal(0),
	look: ui.NewSignal(1), speed: ui.NewSignal(0), dial: ui.NewSignal(1),
	city:  ui.NewSignal(1),
	fruit: ui.NewSignal(""),

	volume: ui.NewSignal(40.0), gain: ui.NewSignal(60.0), tone: ui.NewSignal(20.0), mix: ui.NewSignal(50.0),
	copies: ui.NewSignal(12.0),
	wheel:  ui.NewSignal(5),
	dotX:   ui.NewSignal(2), dotY: ui.NewSignal(2),

	name: ui.NewSignal("Studio monitor"), notes: ui.NewSignal(""), code: ui.NewSignal("42"),
	due: ui.NewSignal(time.Date(2026, 11, 29, 0, 0, 0, 0, time.Local)),
	set: ui.NewSignal(time.Date(2026, 11, 29, 0, 0, 0, 0, time.Local)),

	tab: ui.NewSignal(0), side: ui.NewSignal(0), slide: ui.NewSignal(0),
	open:    []*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)},
	details: ui.NewSignal(false),
	split:   ui.NewSignal(float32(0.4)),
	crumb:   "Spec",

	dialog: ui.NewSignal(false), danger: ui.NewSignal(false),
	drawer: ui.NewSignal(false), palette: ui.NewSignal(false), popover: ui.NewSignal(false),
	wrap:  ui.NewSignal(true),
	rows:  ui.NewSet(0),
	track: ui.NewSignal(1),

	minutes:  ui.NewSignal(25.0),
	running:  ui.NewSignal(false),
	elapsed:  ui.NewSignal(time.Duration(0)),
	timerMod: ui.NewSignal(0),
	chime:    ui.NewSignal(true),
}

func click(name string) {
	st.clicks[name].Update(func(n int) int { return n + 1 })
	logEvent("点击 %s", name)
}

func keysPage() {
	grid(func() {
		demo("Button", "按下时键帽下沉 2px、底部厚度变薄；主键为主色，浅主色时字为深色；危险键为红色。音效：按下'咔'、抬起轻'嗒'，主键更低沉。", func() {
			ui.Row().Style(s.Gap(12), s.GapY(16), s.Wrap(true), s.Align(s.Center)).Children(func() {
				hw.Button("Cancel", hw.ButtonProps{}).OnClick(func() { click("Cancel") })
				hw.Button("Save", hw.ButtonProps{Tone: hw.Primary}).OnClick(func() { click("Save") })
				hw.Button("Delete", hw.ButtonProps{Tone: hw.Danger}).OnClick(func() { click("Delete") })
				hw.Button("", hw.ButtonProps{Round: true}).OnClick(func() { click("More") })
				hw.Button("", hw.ButtonProps{Round: true, Icon: hw.IconPlay}).OnClick(func() { click("Play") })
			})
		}, func() string {
			return fmt.Sprintf("Cancel %d · Save %d · Delete %d · More %d · Play %d",
				st.clicks["Cancel"].Get(), st.clicks["Save"].Get(), st.clicks["Delete"].Get(),
				st.clicks["More"].Get(), st.clicks["Play"].Get())
		})
		demo("ButtonGroup", "一整块键帽分成几段，按住哪段哪段变暗。横向的前后两段按住不放会连续触发（约 0.4 秒后每 80 毫秒一次，每次一声'嗒'）。", func() {
			ui.Row().Style(s.Gap(20), s.Align(s.Center)).Children(func() {
				hw.ButtonGroup([]hw.RockerPart{
					{Label: "Back", Icon: hw.IconChevronLeft, Repeat: true},
					{Label: "Play", Icon: hw.IconPlay},
					{Label: "Next", Icon: hw.IconChevronRight, Repeat: true},
				}, false, false, func(i int) {
					st.rocker.Set(i + 1)
					st.clicks["rocker"].Update(func(n int) int { return n + 1 })
					logEvent("摇杆键 第 %d 段", i+1)
				})
				hw.ButtonGroup([]hw.RockerPart{
					{Label: "Up", Icon: hw.IconPlus},
					{Label: "Down", Icon: hw.IconMinus},
				}, true, true, func(i int) {
					st.rockerV.Set(i + 1)
					logEvent("竖向摇杆 第 %d 段", i+1)
				})
			})
		}, func() string {
			return fmt.Sprintf("横向最后按的段 %d（共触发 %d 次）· 竖向 %d",
				st.rocker.Get(), st.clicks["rocker"].Get(), st.rockerV.Get())
		})
		demo("Toggle · Toolbar", "开着的键右上角指示灯亮主色；分隔线把两组隔开。", func() {
			hw.Toolbar(func() {
				for _, t := range []struct {
					l  string
					on *ui.Signal[bool]
				}{{"B", st.bold}, {"I", st.italic}, {"U", st.under}} {
					t := t
					hw.Toggle(t.l, nil, t.on).OnChange(func() {
						logEvent("%s → %s", t.l, yes(t.on.Peek()))
					})
				}
				hw.ToolbarSeparator()
				clearSig := ui.NewSignal(false)
				hw.Toggle("Clear", hw.IconClose, clearSig).OnChange(func() {
					clearSig.Set(false)
					st.bold.Set(false)
					st.italic.Set(false)
					st.under.Set(false)
					logEvent("清除格式")
				})
			})
		}, func() string {
			return fmt.Sprintf("B %s · I %s · U %s", yes(st.bold.Get()), yes(st.italic.Get()), yes(st.under.Get()))
		})
		demo("ToggleGroup", "一次只有一个键亮灯。", func() {
			first := true
			ui.Watch(st.align.Get, func(now, prev int) {
				if first {
					first = false
					return
				}
				if now != prev {
					logEvent("对齐 → %d", now)
				}
			})
			hw.ToggleGroup([]hw.ToggleOption{
				{Label: "Left", Icon: hw.IconAlignLeft},
				{Label: "Center", Icon: hw.IconAlignCenter},
				{Label: "Right", Icon: hw.IconAlignRight},
			}, st.align)
		}, func() string { return []string{"左对齐", "居中", "右对齐"}[st.align.Get()] })
		demo("Pagination", "当前页是主色键；首页尾页之外用省略号；在首页时上一页键不可用。", func() {
			first := true
			ui.Watch(st.page.Get, func(now, prev int) {
				if first {
					first = false
					return
				}
				if now != prev {
					logEvent("页码 → %d", now)
				}
			})
			hw.Pagination(st.page, 12)
		}, func() string { return fmt.Sprintf("第 %d 页 / 共 12 页", max(1, st.page.Get())) })
	})
}

func choicePage() {
	grid(func() {
		demo("Checkbox", "未选中时深色键帽高出凹槽 11px；选中后落进凹槽、文字变暗。音效：按下锁住是轻'卡'声；再按弹起是'嗒'加弹簧声。", func() {
			ui.Row().Style(s.Gap(14), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
					hw.Checkbox("Loop", st.loop).OnChange(func() {
						logEvent("Loop → %s", yes(st.loop.Peek()))
					})
				})
				ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
					hw.Checkbox("Shuffle", st.shuffle).OnChange(func() {
						logEvent("Shuffle → %s", yes(st.shuffle.Peek()))
					})
				})
			})
		}, func() string { return fmt.Sprintf("Loop %s · Shuffle %s", yes(st.loop.Get()), yes(st.shuffle.Get())) })
		demo("Switch", "点击切换；也可以按住滑块左右拖动，跟手移动，松手停到较近的一侧。切换时有一声低沉的'咔'。", func() {
			ui.Row().Style(s.Gap(40)).Children(func() {
				hw.Switch("Wi-Fi", st.wifi).OnChange(func() {
					logEvent("Wi-Fi → %s", yes(st.wifi.Peek()))
				})
				hw.Switch("Sound", st.sound).OnChange(func() {
					logEvent("Sound → %s", yes(st.sound.Peek()))
				})
			})
		}, func() string { return fmt.Sprintf("Wi-Fi %s · Sound %s", yes(st.wifi.Get()), yes(st.sound.Get())) })
		demo("RadioGroup", "选中键的左上角指示灯亮主色；可用方向键切换。", func() {
			hw.RadioGroup("Plan", []string{"Free", "Pro", "Team"}, st.plan)
		}, func() string { return []string{"Free", "Pro", "Team"}[st.plan.Get()] })
		demo("Segmented", "点击选段；也可以按住后左右拖动，浅色键跟手移动，经过的段依次选中并'嗒'一声，松手吸附到位。", func() {
			hw.Segmented("Mode", []string{"Auto", "Manual", "Off"}, st.mode)
		}, func() string { return []string{"Auto", "Manual", "Off"}[st.mode.Get()] })
		demo("SlideSwitch", "点击档位；也可以按住拨杆或档位拖动，拨杆连续跟手，经过的档位依次选中并'嗒'一声。", func() {
			ui.Row().Style(s.Gap(40), s.Align(s.Start)).Children(func() {
				hw.SlideSwitch("Look", []string{"Warm", "Neutral", "Cool"}, st.look, false)
				hw.SlideSwitch("Speed", []string{"Fast", "Mid", "Slow"}, st.speed, true)
			})
		}, func() string {
			return fmt.Sprintf("横向 %s · 竖向 %s",
				[]string{"Warm", "Neutral", "Cool"}[st.look.Get()],
				[]string{"Fast", "Mid", "Slow"}[st.speed.Get()])
		})
		demo("ModeDial", "点档位；也可以按住旋钮或档位绕圈拖动，指针转到最近的档位，每换一档'嗒'一声。", func() {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				hw.ModeDial("Effort", []string{"Low", "Med", "High", "Max"}, st.dial, 0)
			})
		}, func() string { return []string{"Low", "Med", "High", "Max"}[st.dial.Get()] })
		demo("Select", "上下拖动滚轮（跟手滚动），或点上下的选项；每过一行'嗒'一声。聚焦后可用方向键。", func() {
			hw.Select("City", []string{"Berlin", "Paris", "Tokyo", "Lima", "Oslo", "Cairo"}, st.city)
		}, func() string { return []string{"Berlin", "Paris", "Tokyo", "Lima", "Oslo", "Cairo"}[st.city.Get()] })
		demo("Combobox", "输入时下拉黑屏只列出匹配项；高亮项前有块状光标；回车或点击选中。", func() {
			hw.Combobox("Fruit", []string{"Apple", "Apricot", "Banana", "Cherry", "Grape", "Mango"}, st.fruit, func(v string) {
				logEvent("选中 %s", v)
			})
		}, func() string { return fmt.Sprintf("值：%q", st.fruit.Get()) })
	})
}

func valuesPage() {
	grid(func() {
		demo("Slider · Meter · Progress", "拖动推子，下方两条 LED 跟随亮起；每经过 1/20 量程'嗒'一声。", func() {
			hw.Slider("Volume", st.volume, hw.SliderProps{Max: 100, Step: 1})
			hw.Meter("Level", func() float64 { return st.volume.Get() / 100 })
			hw.Progress("Upload", func() float64 { return 1 - st.volume.Get()/100 })
		}, func() string { return fmt.Sprintf("Volume %.0f", st.volume.Get()) })
		demo("Knob", "上下拖动旋钮或用方向键；外圈刻度亮到当前值，每亮/灭一格'嗒'一声。", func() {
			ui.Row().Style(s.Gap(28)).Children(func() {
				hw.Knob("Gain", st.gain)
				hw.Knob("Tone", st.tone)
				hw.Knob("Mix", st.mix)
			})
		}, func() string {
			return fmt.Sprintf("Gain %.0f · Tone %.0f · Mix %.0f", st.gain.Get(), st.tone.Get(), st.mix.Get())
		})
		demo("Stepper", "减号和加号键改变数值，按住不放连续增减；到 0 时减号不可用。", func() {
			first := true
			ui.Watch(st.copies.Get, func(now, prev float64) {
				if first {
					first = false
					return
				}
				if now != prev {
					logEvent("份数 → %.0f", now)
				}
			})
			hw.Stepper("Copies", st.copies, 0, 20, 1)
		}, func() string { return fmt.Sprintf("%.0f", st.copies.Get()) })
		demo("PageWheel", "左右拖动滚筒，数字跟手滚动，快速甩动松手会继续滚几页；每翻一页'嗒'一声；两侧圆键按住连续翻页。", func() {
			first := true
			ui.Watch(st.wheel.Get, func(now, prev int) {
				if first {
					first = false
					return
				}
				if now != prev {
					logEvent("滚轮页码 → %d", now)
				}
			})
			hw.PageWheel(st.wheel, 30)
		}, func() string { return fmt.Sprintf("第 %d 页 / 共 30 页", st.wheel.Get()) })
		demo("DPad", "按哪个方向，十字键就朝哪边倾斜，按住不放连续移动；右边的点会移动。聚焦后可用方向键。", func() {
			ui.Row().Style(s.Gap(30), s.Align(s.Center)).Children(func() {
				hw.DPad("Move", func(dir rune) {
					switch dir {
					case 'U':
						st.dotY.Set(max(0, st.dotY.Peek()-1))
					case 'D':
						st.dotY.Set(min(4, st.dotY.Peek()+1))
					case 'L':
						st.dotX.Set(max(0, st.dotX.Peek()-1))
					case 'R':
						st.dotX.Set(min(4, st.dotX.Peek()+1))
					}
				})
				hw.Lcd(hw.LcdProps{Tag: "Position"}, func() {
					dots := ui.Box().Style(s.Width(5*14), s.Height(5*14))
					dots.Draw(func(p *ui.Painter, r ui.Rect) {
						tk := theme.TokensFor(p.Theme())
						dx, dy := st.dotX.Peek(), st.dotY.Peek()
						for y := range 5 {
							for x := range 5 {
								rc := ui.Rect{X: r.X + float32(x)*14 + 3, Y: r.Y + float32(y)*14 + 3, W: 8, H: 8}
								col := tk.LCDPrint.Alpha(0.08)
								if x == dx && y == dy {
									col = tk.LCDPrint
								}
								p.Fill(rc, col, 1)
							}
						}
					})
					ui.Effect(func() {
						st.dotX.Get()
						st.dotY.Get()
						dots.Repaint()
					})
				}).Style(s.Width(110))
			})
		}, func() string { return fmt.Sprintf("x %d · y %d", st.dotX.Get(), st.dotY.Get()) })
	})
}

func inputPage() {
	grid(func() {
		demo("TextField", "黑色玻璃输入框；打字有键盘声：普通键'嗒'、空格更低沉、回车和删除更重，抬键时轻响，按住重复只有细'嗒'。", func() {
			hw.TextField("Name", st.name)
		}, func() string { return fmt.Sprintf("%q", st.name.Get()) })
		demo("TextArea", "多行输入，回车换行，高度随内容增长。", func() {
			hw.TextArea("Notes", st.notes, "Write something")
		}, func() string {
			v := st.notes.Get()
			return fmt.Sprintf("%d 个字符 · %d 行", len([]rune(v)), strings.Count(v, "\n")+1)
		})
		demo("OTP", "点击后输入，每格一个字符；当前格有主色描边；超过 6 位不再接受。", func() {
			hw.OTP("Code", st.code, 6)
		}, func() string {
			v := st.code.Get()
			return fmt.Sprintf("%q（%d/6）", v, len(v))
		})
		demo("DatePicker", "点日历图标弹出日期设定面板，改动后输入框里的日期同步。", func() {
			first := true
			ui.Watch(st.due.Get, func(now, prev time.Time) {
				if first {
					first = false
					return
				}
				if !now.Equal(prev) {
					logEvent("截止日期 → %s", now.Format("2006-01-02"))
				}
			})
			hw.DatePicker("Due", st.due)
		}, func() string { return st.due.Get().Format("2006-01-02 Monday") })
		demo("DateSetter", "点年/月/日选择要改的字段（亮起）；绕拨轮拖动或按方向键改值；中间 SET 键切到下一字段；月历中当天亮。", func() {
			hw.DateSetter("Date", st.set)
		}, func() string { return st.set.Get().Format("2006-01-02 Monday") })
	})
}

func screensPage() {
	c := ui.Current()
	now := ui.NewSignal(c.Now())
	var cancel func()
	var tickClock func()
	tickClock = func() {
		cur := c.Now()
		now.Set(cur)
		cancel = c.After(time.Second-time.Duration(cur.Nanosecond()), tickClock)
	}
	cancel = c.After(time.Second-time.Duration(c.Now().Nanosecond()), tickClock)
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})

	grid(func() {
		demo("Lcd · LcdDigits", "灰色反光屏；数字背后能淡淡看到未点亮的 8；三种尺寸。实时时钟每秒更新。", func() {
			hw.Lcd(hw.LcdProps{Tag: "Time", Size: hw.Large}, func() {
				hw.LcdDigits(func() string { return now.Get().Format("15:04:05") }, "")
			})
			ui.Row().Style(s.Gap(12)).Children(func() {
				hw.Lcd(hw.LcdProps{Tag: "Date"}, func() {
					hw.LcdDigits(func() string { return now.Get().Format("01-02") }, "")
				})
				hw.Lcd(hw.LcdProps{Tag: "Sec", Size: hw.Small}, func() {
					hw.LcdDigits(func() string { return now.Get().Format("05") }, "")
				})
			})
		}, nil)
		demo("BarGraph", "黑屏上分段 LED，亮段有辉光，未亮段淡淡可见；电平随时间变化。", func() {
			hw.BarGraph(func() []float32 {
				t := float64(now.Get().UnixMilli()) / 1000
				vals := make([]float32, 12)
				for i := range vals {
					vals[i] = float32(0.5 + 0.45*math.Sin(t*1.3+float64(i)*0.7))
				}
				return vals
			}, 18)
		}, nil)
		demo("Display", "粗黑边框里的屏幕，左上有反光；下方印标签。", func() {
			hw.Display("Preview", 16.0/9, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
					ui.Text(func() string { return now.Get().Format("15:04") }).Style(s.FontSize(40), s.FontWeight(s.Weight(200)))
					ui.Text("SPEC-01").Style(s.FontSize(10), s.LetterSpacing(2), s.TextColor(s.RGBA(255, 255, 255, 0.5)))
				})
			})
		}, nil)
		demo("CodeBlock", "行号、关键字/字符串/注释着色；点右侧小标签复制代码。", func() {
			hw.CodeBlock("Go", "// Apply the skin at the top of the view.\nfunc view() {\n\tcfg.Apply()\n\thw.Button(\"Save\", hw.ButtonProps{Tone: hw.Primary})\n}", func() {
				logEvent("代码已复制")
				c.AddToast(ui.Toast{Title: "Copied", Description: "代码已复制到剪贴板"})
			})
		}, nil)
		demo("ItemList", "灰色 LCD 上的表格；选中行两端有短横线、文字加粗，并显示 40% 的进度底色。", func() {
			rows := [][]string{{"alpha.wav", "2 MB", "0:31"}, {"beta.wav", "5 MB", "1:12"}, {"gamma.wav", "1 MB", "0:08"}, {"delta.wav", "3 MB", "0:47"}}
			hw.ItemList("Tracks", []hw.ListColumn{{Label: "Name"}, {Label: "Size", Width: 60, End: true}, {Label: "Time", Width: 50, End: true}},
				len(rows), func(r, i int) string { return rows[r][i] }, st.track, 0.4)
		}, func() string { return fmt.Sprintf("选中第 %d 行", st.track.Get()+1) })
	})
}

func layoutPage() {
	grid(func() {
		demo("Alert", "印刷式括号框，标题旁有状态灯：信息蓝、成功绿、警告黄、危险红、中性灰。", func() {
			hw.Alert(hw.Info, "Update ready", "Version 2.1 installs on restart.")
			hw.Alert(hw.Success, "Saved", "All changes are stored.")
			hw.Alert(hw.Warning, "Low battery", "Plug in soon.")
			hw.Alert(hw.Alarm, "Disk full", "Free some space to keep recording.")
			hw.Alert(hw.Neutral, "Note", "Neutral tone.")
		}, nil)
		demo("Badge · Separator", "凸起小标签，左侧色条有辉光（中性无辉光）。", func() {
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				hw.Badge("Neutral", hw.Neutral)
				hw.Badge("Info", hw.Info)
				hw.Badge("Success", hw.Success)
				hw.Badge("Warning", hw.Warning)
				hw.Badge("Danger", hw.Alarm)
			})
			hw.Separator()
		}, nil)
		demo("Avatar", "点阵图案由名字决定、左右对称；改名字图案会变。三种尺寸。", func() {
			hw.TextField("Name", st.name)
			ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
				hw.Avatar(st.name, hw.Small)
				hw.Avatar(st.name, hw.Medium)
				hw.Avatar(st.name, hw.Large)
			})
		}, nil)
		demo("Feed", "每行：头像、加粗的人名和动作、右侧灰色时间。", func() {
			hw.Feed([]hw.FeedItem{
				{Who: "Ada", What: "pushed to main", When: "2m"},
				{Who: "Lin", What: "opened a review", When: "1h"},
				{Who: "Grace", What: "merged #42", When: "3h"},
			})
		}, nil)
		demo("Fieldset · Breadcrumb", "括号框中间印标题；面包屑最后一项亮灯，前面的可点。", func() {
			hw.Fieldset("Output", func() {
				hw.Breadcrumb([]string{"Home", "Projects", st.crumb}, func(i int) {
					logEvent("面包屑 → %d", i)
				})
			})
		}, nil)
		demo("Skeleton", "加载占位：方块和逐行变短的条。", func() {
			hw.Skeleton(3)
		}, nil)
		demo("Label · Value · Caption", "三种印刷文字：8px 标签、10px 灰色读数、10px 标题。", func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				hw.Label("Label")
				hw.Value("Value 42")
				hw.Caption("Caption")
			})
		}, nil)
	})
}

func navPage() {
	grid(func() {
		demo("Tabs", "选中的键被按进凹槽、键帽上的灯亮；未选中的键凸起；下方显示对应页面。", func() {
			hw.Tabs([]string{"Overview", "Usage", "Rules"}, st.tab, func(i int) {
				ui.Text([]string{"概览页的内容。", "用量页的内容。", "规则页的内容。"}[i])
			})
		}, func() string { return fmt.Sprintf("第 %d 个标签", st.tab.Get()+1) })
		demo("SideTabs", "侧边拨杆滑到选中项；右侧面板内容随之切换。", func() {
			hw.SideTabs([]string{"One", "Two", "Three"}, st.side, func(i int) {
				ui.Text(fmt.Sprintf("面板 %d", i+1))
			})
		}, func() string { return fmt.Sprintf("第 %d 项", st.side.Get()+1) })
		demo("Navbar", "本 app 顶部就是 Navbar：当前页灯亮，其余灰灯；悬停时文字变深。", func() {
			ui.Text("见窗口顶部。").Style(s.TextColor(s.Palette.TextMuted))
		}, func() string { return pages[current.Get()].name })
		demo("Accordion · Collapsible", "点标题展开/收起；展开时右侧灯亮；内容在凹陷面板里。", func() {
			hw.Accordion([]hw.AccordionItem{
				{Label: "General", Open: st.open[0], Body: func() { ui.Text("常规设置。") }},
				{Label: "Advanced", Open: st.open[1], Body: func() { ui.Text("高级设置。") }},
				{Label: "About", Open: st.open[2], Body: func() { ui.Text("SPEC-01 for MyGo.") }},
			})
			hw.Collapsible("Details", st.details, func() { ui.Text("折叠的详情。") })
		}, func() string { return fmt.Sprintf("展开：%s · Details %s", listSignals(st.open), yes(st.details.Get())) })
		demo("ScrollArea", "内容超出时可滚动，滚动条为主色细条。", func() {
			hw.ScrollArea(150, func() {
				for i := 1; i <= 20; i++ {
					hw.ScrollRow(fmt.Sprintf("Row %d", i))
				}
			})
		}, nil)
		demo("Resizable", "拖动中间手柄改变两侧宽度（20%–80%），每 5% '嗒'一声；聚焦后可用左右键。", func() {
			hw.Resizable(st.split, func() { hw.PanelLabel("Left") }, func() { hw.PanelLabel("Right") })
		}, func() string {
			v := st.split.Get()
			return fmt.Sprintf("左 %.0f%% · 右 %.0f%%", v*100, (1-v)*100)
		})
		demo("Carousel", "两侧圆键或圆点切换；也可以在屏幕上左右滑动，内容跟手，拖过 1/3 或快速甩动就翻页。", func() {
			hw.Carousel(4, st.slide, func(i int) {
				hw.SlideText([]string{"Slide A", "Slide B", "Slide C", "Slide D"}[i])
			})
		}, func() string { return fmt.Sprintf("第 %d 张", st.slide.Get()+1) })
	})
}

func overlayPage() {
	c := ui.Current()
	grid(func() {
		demo("Dialog", "背景变成磨砂；黑屏上有标题、指示灯和闪烁的块状光标；点外面或按 Esc 取消。", func() {
			ui.Row().Style(s.Gap(10)).Children(func() {
				hw.Button("Open dialog", hw.ButtonProps{}).OnClick(func() { st.dialog.Set(true) })
				hw.Button("Danger dialog", hw.ButtonProps{}).OnClick(func() { st.danger.Set(true) })
			})
		}, func() string {
			return fmt.Sprintf("确认 %d · 取消 %d", st.clicks["dialog-ok"].Get(), st.clicks["dialog-cancel"].Get())
		})
		demo("Popover", "从按钮下方弹出灰色 LCD 面板；点外面关闭。", func() {
			b := hw.Button("Share", hw.ButtonProps{}).OnClick(func() {
				st.popover.Set(!st.popover.Peek())
			})
			hw.Popover(b, st.popover, 300, hw.PopoverProps{
				Title: "Share", Description: "Anyone with the link can view.",
				Actions: func() {
					hw.Button("Copy link", hw.ButtonProps{Tone: hw.Primary}).Style(s.Height(32)).OnClick(func() {
						st.popover.Set(false)
						logEvent("复制链接")
					})
				},
			})
		}, func() string { return "打开：" + yes(st.popover.Get()) })
		demo("Menu · ContextMenu", "圆键弹出菜单；虚线区域右键弹出菜单；悬停项为深色反白。", func() {
			items := []string{"Rename", "Duplicate", "Archive"}
			hw.Menu("More", items, func(i int) { logEvent("菜单 → %s", items[i]) })
			ctxItems := []string{"Copy", "Paste", "Delete"}
			hw.ContextMenu("在这里右键", ctxItems, func(i int) { logEvent("右键菜单 → %s", ctxItems[i]) })
		}, nil)
		demo("Menubar", "打开的菜单键被按下；Wrap 是可勾选项（左侧圆点）。", func() {
			hw.Menubar([]hw.MenubarMenu{
				{Label: "File", Items: []hw.MenuItem{{Label: "New"}, {Label: "Open"}, {Label: "Save"}}},
				{Label: "Edit", Items: []hw.MenuItem{{Label: "Undo"}, {Label: "Wrap", Checked: st.wrap}}},
				{Label: "View", Items: []hw.MenuItem{{Label: "Zoom in"}, {Label: "Zoom out"}}},
			}, func(m, i int) {
				logEvent("菜单栏 → %d/%d", m+1, i+1)
			})
		}, func() string { return "Wrap " + yes(st.wrap.Get()) })
		demo("Tooltip · HoverCard", "悬停按钮约 0.6 秒出现小 LCD 提示；悬停 @ada 出现个人卡片。", func() {
			ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
				hw.Tooltip(hw.Button("B", hw.ButtonProps{}), "Bold")
				hw.Tooltip(hw.Button("I", hw.ButtonProps{}), "Italic")
				a := ui.Text("@ada").Focusable().Style(
					s.Underline(true),
					s.TextColor(func() s.Color { return theme.TokensOf().KeyInk }),
				)
				hw.HoverCard(a, 268, func() { hw.ProfileCard("Ada Lovelace", "Wrote the first program.", "@ada · online") })
			})
		}, nil)
		demo("Toaster", "窗口底部弹出 LCD 通知，约 4 秒后消失；悬停时暂停；Undo 键执行动作。", func() {
			hw.Button("Show toast", hw.ButtonProps{}).OnClick(func() {
				c.AddToast(ui.Toast{Title: "Saved", Description: "Your changes are stored.", Action: "Undo",
					OnAction: func() { logEvent("通知 → Undo") }})
			})
		}, nil)
		demo("Drawer", "从窗口底部升起的面板；按住面板往下拖会跟手下移，拖过 1/3 或快速下甩就关闭。打开时有'噗'一声。", func() {
			hw.Button("Open drawer", hw.ButtonProps{}).OnClick(func() { st.drawer.Set(true) })
		}, nil)
		demo("CommandPalette", "终端样式黑屏，输入即过滤；第一项默认高亮，回车执行。", func() {
			hw.CommandTrigger("Search…", "⌘K").OnClick(func() { st.palette.Set(true) })
		}, nil)
	})
	hw.Dialog(st.dialog, hw.DialogProps{
		Title: "Save changes?", Description: "Your edits will be kept.", Confirm: "Save",
		OnConfirm: func() { click("dialog-ok") },
		OnCancel:  func() { click("dialog-cancel") },
	})
	hw.Dialog(st.danger, hw.DialogProps{
		Title: "Delete track?", Description: "This cannot be undone.", Confirm: "Delete", Danger: true,
		OnConfirm: func() { click("dialog-ok") },
		OnCancel:  func() { click("dialog-cancel") },
	})
	hw.Drawer(st.drawer, hw.DrawerProps{
		Title: "Filters", Description: "Narrow the list.",
		Body: func() {
			hw.Segmented("Sort", []string{"Name", "Date", "Size"}, st.mode)
		},
		OnConfirm: func() { logEvent("抽屉 → 1") },
		OnCancel:  func() { logEvent("抽屉 → -1") },
	})
	hw.CommandPalette(st.palette, []string{"New file", "Open recent", "Settings", "Toggle theme", "Quit"}, func(i int) {
		logEvent("命令 → %d", i+1)
		if i == 3 {
			keyIndex.Set((keyIndex.Peek() + 1) % len(keyColors))
		}
	})
}

func dataPage() {
	rows := [][]string{{"api", "Ready", "main", "2h"}, {"web", "Building", "dev", "5m"}, {"docs", "Error", "fix/links", "1d"}}
	demo("DataTable", "表头勾选键全选/全不选；每行勾选键亮灯、行底色变为主色淡色；状态列用徽章。", func() {
		// On a phone the table keeps its width and scrolls sideways.
		wide(560, func() {
			hw.DataTable([]hw.TableColumn{
				{Width: 46}, {Label: "Deployment", Strong: true}, {Label: "Status"}, {Label: "Branch"}, {Label: "Age", Muted: true, Width: 80},
			}, len(rows), func(r, i int) {
				switch i {
				case 0:
				case 2:
					tone := map[string]hw.BadgeTone{"Ready": hw.Success, "Building": hw.Warning, "Error": hw.Alarm}[rows[r][1]]
					hw.Badge(rows[r][1], tone)
				default:
					ui.Text(rows[r][map[int]int{1: 0, 3: 2, 4: 3}[i]])
				}
			}, st.rows)
		})
	}, func() string { return "选中：" + listSet(st.rows, len(rows)) })
}

func devicePage() {
	c := ui.Current()
	tickNow := ui.NewSignal(c.Now())
	var cancel func()
	var stepTimer func()
	stepTimer = func() {
		if !st.running.Peek() {
			return
		}
		now := c.Now()
		tickNow.Set(now)
		left := time.Duration(st.minutes.Peek()*float64(time.Minute)) - st.elapsed.Peek() - now.Sub(st.started)
		if left <= 0 {
			st.running.Set(false)
			st.elapsed.Set(0)
			logEvent("计时结束")
			c.AddToast(ui.Toast{Title: "Time's up", Description: "计时结束。"})
			return
		}
		cancel = c.After(250*time.Millisecond, stepTimer)
	}
	ui.Watch(st.running.Get, func(run, _ bool) {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if run {
			cancel = c.After(250*time.Millisecond, stepTimer)
		}
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})

	firstMod := true
	ui.Watch(st.timerMod.Get, func(now, prev int) {
		if firstMod {
			firstMod = false
			return
		}
		if now != prev {
			st.minutes.Set([]float64{25, 5, 15}[now])
			st.running.Set(false)
			st.elapsed.Set(0)
		}
	})
	firstMin := true
	ui.Watch(st.minutes.Get, func(now, prev float64) {
		if firstMin {
			firstMin = false
			return
		}
		clamped := max(1, math.Round(now))
		if clamped != now {
			st.minutes.Set(clamped)
			return
		}
		if now != prev && !st.running.Peek() {
			st.elapsed.Set(0)
		}
	})

	secsLeft := func() int {
		left := time.Duration(st.minutes.Get()*float64(time.Minute)) - st.elapsed.Get()
		if st.running.Get() {
			left -= tickNow.Get().Sub(st.started)
		}
		if left < 0 {
			left = 0
		}
		return int(math.Ceil(left.Seconds()))
	}

	// On a phone the device takes the screen's width, its card under it.
	ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Start),
		s.Dynamic(func() s.Attr {
			if isCompact() {
				return s.Of(s.Direction(s.Vertical), s.Gap(20))
			}
			return s.Of(s.Direction(s.Horizontal), s.Gap(28))
		}),
	).Children(func() {
		hw.Device(hw.DeviceProps{
			Model: "TM-1", Name: "Timer", Width: 440,
			OffFunc: func() bool { return !st.running.Get() },
		}, func() {
			hw.Lcd(hw.LcdProps{
				TagFunc: func() string { return []string{"Focus", "Break", "Long"}[st.timerMod.Get()] },
				Size:    hw.Large,
			}, func() {
				hw.LcdDigits(func() string {
					secs := secsLeft()
					return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
				}, "")
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.End)).Children(func() {
				ui.Column().Style(s.Grow(1)).Children(func() {
					hw.SlideSwitch("Mode", []string{"Focus", "Break", "Long"}, st.timerMod, false)
				})
				hw.Knob("Minutes", st.minutes)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() { hw.Checkbox("Loop", st.loop) })
				ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() { hw.Checkbox("Chime", st.chime) })
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				hw.Button("Reset", hw.ButtonProps{}).Style(s.Grow(1), s.Basis(0)).OnClick(func() {
					st.running.Set(false)
					st.elapsed.Set(0)
					logEvent("计时器重置")
				})
				hw.Button(func() string {
					if st.running.Get() {
						return "Pause"
					}
					return "Start"
				}, hw.ButtonProps{Tone: hw.Primary}).Style(s.Grow(1), s.Basis(0)).OnClick(func() {
					if st.running.Peek() {
						st.elapsed.Set(st.elapsed.Peek() + c.Now().Sub(st.started))
						st.running.Set(false)
						logEvent("计时器 → Pause")
					} else {
						st.started = c.Now()
						tickNow.Set(st.started)
						st.running.Set(true)
						logEvent("计时器 → Start")
					}
				})
			})
		}).Style(s.Width(func() s.Length {
			if isCompact() {
				return s.Px(min(float32(440), c.Size().Get().Width-2*margin()))
			}
			return s.Px(440)
		}))
		ui.Column().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			demo("Device", "整机由组件拼成：铭牌电源灯在运行时亮；旋钮设分钟；模式拨杆切换预设；Start 开始倒计时，结束时弹出通知。", func() {
				hw.Meter("Progress", func() float64 {
					total := st.minutes.Get() * 60
					if total <= 0 {
						return 0
					}
					return 1 - float64(secsLeft())/total
				})
			}, func() string {
				state := "停止"
				if st.running.Get() {
					state = "运行中"
				}
				return fmt.Sprintf("%s · 剩余 %d 秒", state, secsLeft())
			})
		})
	})
}
