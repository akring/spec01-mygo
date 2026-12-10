# spec01-mygo

[SPEC-01](https://github.com/shuding/spec-01) 硬件风格组件库的 [MyGo](https://github.com/egoist/mygo) 原生 UI 移植：浅色注塑面板、立在孔里的按键、锁定键、凹槽里的开关、LCD、LED 电平条和印刷标签。结构参照 [lobe-mygo](https://github.com/lobehub/lobe-mygo)：`theme` 包提供 token，`hw` 包提供组件。

![](./.github/gallery.png)

## 版本与安装

MyGo 1.0 重写了原生 UI 引擎，与 0.x 不兼容。请按项目使用的 MyGo 版本选择对应版本：

| MyGo 版本 | 安装命令 | 分支 / 标签 |
|---|---|---|
| MyGo 1.0（`v1.0.0-beta.10`+） | `go get github.com/akring/spec01-mygo@v1.0.0-beta.1` | `main` / `v1.0.0-beta.1` |
| MyGo 0.x（`v0.10.0`） | `go get github.com/akring/spec01-mygo@v0.1.0` | `v0` / `v0.1.0` |

## 使用

```go
import (
	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

var (
	cfg      = theme.NewConfig(theme.OrangeRed) // 只创建一次；theme.Default() 是黑色按键
	soundOn  = ui.NewSignal(true)
)

func view() {
	cfg.Apply() // 纸色背景、墨色文字、IBM Plex Mono、主色
	hw.Root(func() {
		hw.Button("Save", hw.ButtonProps{Tone: hw.Primary}).OnClick(func() { /* … */ })
		hw.Switch("Sound", soundOn)
		hw.Lcd(hw.LcdProps{Tag: "Focus"}, func() { hw.LcdDigits("25:00", "") })
	})
}
```

主色是一个 OKLCH 值 `theme.KeyColor{L, C, H}`，和原版 `keyColor` 一致。按键、文字墨色、指示灯、屏幕发光色等都由它按原版 `tokens.css` 的规则推导，浅色主色（如黄色）会自动换成深色字。

## 组件

| 分类 | 组件 |
|---|---|
| 按键 | `Button`（`Secondary`/`Primary`/`Danger`/`Round`）、`ButtonGroup`（摇杆键）、`Toggle`、`ToggleGroup`、`Toolbar`、`Pagination` |
| 选择 | `Checkbox`（锁定键）、`Switch`、`RadioGroup`、`Segmented`、`SlideSwitch`、`ModeDial`、`Select`（滚轮）、`Combobox` |
| 数值 | `Slider`、`Knob`、`Stepper`、`Meter`、`Progress`、`PageWheel`、`DPad` |
| 文本输入 | `TextField`/`Input`、`TextArea`、`OTP`、`DatePicker`、`DateSetter`（日历 + 拨轮） |
| 屏幕 | `Lcd`/`LcdDigits`、`BarGraph`、`Display`、`CodeBlock`、`ItemList` |
| 版式 | `Card`、`Fieldset`、`Alert`、`Badge`、`Avatar`、`Feed`、`Skeleton`、`Separator`、`Breadcrumb`、`Label`/`Value`/`Caption` |
| 导航与布局 | `Tabs`、`SideTabs`、`Navbar`、`Accordion`、`Collapsible`、`ScrollArea`、`Resizable`、`Carousel`、`Device`/`DevicePlate` |
| 浮层 | `Dialog`、`Popover`、`Menu`、`Menubar`、`ContextMenu`、`Tooltip`、`HoverCard`、`Toaster`、`Drawer`、`CommandPalette` |
| 数据 | `DataTable` |

## 音效与手感

`sound` 包移植了原版 `sound.ts` 的 15 种音色，全部实时合成（噪声经滤波做"咔哒"、音调下滑做键体），每次播放随机微调音高和音量。组件会在对应的时机自动发声：按键按下和抬起、锁定键的卡扣、档位和刻度的"嗒"、屏幕选项的蜂鸣、弹出层打开、文本框打字。`sound.SetEnabled(false)` 可整体静音。在手机上每种音效还会配上对应的震动（按原版 `haptics.ts` 的对应关系：普通键轻、主键和锁定键中、刻度与选项为选择震感、结果为系统的成功/警告/错误），静音不影响震动，`sound.SetHaptics(false)` 可单独关闭。

开关、分段控件、拨杆开关、侧边标签、模式拨盘、滚轮选择、页码滚筒、推子、旋钮、轮播、抽屉都支持跟手拖动；方向键、摇杆键、步进器、翻页键按住会连续触发。单行输入框使用原版的块状光标。手指轻点时，按键至少走完 130 毫秒的完整行程：键帽按到底再弹起，抬起声在弹起时补上，按住连发的键也会触发一次。

浮层组件另有静态版本（`DialogPanel`、`PopoverPanel`、`DrawerPanel`、`ToastCard`、`ProfileCardPlate`），可以直接嵌在页面里。

## 暗色模式

![](./.github/gallery-dark.png)

默认跟随系统。暗色是同一台机器的黑色版：石墨机身、深灰按键，屏幕和孔仍是黑的，LCD 仍是灰底黑字但更暗；主色会相应提亮，默认的黑色主键变成米白色。原版只有浅色，这套配色是本移植自己定的。

```go
cfg.SetAppearance(theme.Dark) // 强制暗色；theme.Light 强制浅色，theme.System 跟随系统（默认）
ui.Themed(cfg.DarkTheme())    // 只让一部分内容用暗色
```

`mygo.Theme.SetSource` 改变整个 app 的外观，皮肤会跟着变，标题栏也一致。自绘内容在样式绑定里用 `theme.TokensOf()`、在 `Draw` 里用 `theme.TokensFor(p.Theme())` 取 token；成对的颜色用 `tk.Gray`、`tk.Pick`，光影用 `tk.Emboss`、`tk.Rim`、`tk.Cast`，它们在浅色下原样返回。窗口背景可设为 `light-dark(#eeeeec, #242423)`，避免启动时闪一下。

## 开发

`examples/demo` 是检查用的演示 app：按分类列出全部组件，每张卡片写明检查要点并实时显示状态，可切换主色、外观和静音。

```sh
go test ./...
go run ./examples/demo                                      # 演示 app
go tool mygo build examples/demo                            # 打包成 .app
go tool mygo dev -platform ios -device <名称或 UDID> examples/demo   # 在 iPhone 上运行（窄屏时自动单列布局）
go run ./examples/demo -snapshot out -width 402 -height 1600  # 导出手机宽度的截图
go run ./examples/gallery                                   # 示例窗口，顶部导航切换页面
go run ./examples/gallery -page controls -snapshot out.png  # 导出某一页的截图
go run ./examples/gallery -orange                           # 橙红主色
go run ./examples/gallery -dark                             # 暗色
SNAP_DIR=/tmp go test ./hw/                                  # 测试，并导出浮层打开时的截图（SNAP_DARK=1 为暗色）
```

## 许可

代码采用 MIT 许可。设计取自 Shu Ding 的 SPEC-01（MIT），字体为 IBM Plex Mono（SIL OFL 1.1），详见 [NOTICE](./NOTICE)。
