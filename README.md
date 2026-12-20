**中文** | [English](README.en.md)

# 游戏放大镜

一款面向全屏游戏的 Windows 屏幕放大镜：按一下热键，整个屏幕以 2 倍放大铺满全屏，视角跟随鼠标或手柄摇杆移动。单文件、纯原生，不需要修改或注入任何游戏。

## 特别之处：为什么适合全屏游戏

- **放大后的画面不会被自己再次拍进去。** 覆盖窗口通过 `SetWindowDisplayAffinity(WDA_EXCLUDEFROMCAPTURE)` 从屏幕捕获中排除，所以放大镜抓到的始终是底下真实的游戏画面，而不是“放大镜里的放大镜”无限套娃。
- **真正覆盖在全屏游戏之上，且完全不抢操作。** 覆盖层是置顶、鼠标穿透、不激活、不进 Alt+Tab 的无边框窗口（`WS_EX_TOPMOST | WS_EX_TRANSPARENT | WS_EX_NOACTIVATE | WS_EX_TOOLWINDOW`），每约半秒重新置顶一次，不会把游戏切到后台，点击和按键照常传给游戏。
- **零注入、零 Hook。** 只用 Windows 原生 GDI 抓屏（`BitBlt`）并拉伸绘制（`StretchBlt`），不往游戏进程里塞 DLL，不改游戏文件，也不依赖 DirectX 钩子，因此对游戏本身没有任何侵入。
- **指哪看哪，鼠标手柄都能拖。** 开启后视角从屏幕中心开始；移动鼠标即 1:1 平移视野，一次从中心拖到屏幕边缘就能看到角落；Xbox 手柄左摇杆同样可平移（带死区，约 0.9 屏/秒），视野自动限制在屏幕范围内。
- **原生轻量。** 纯 Go 调用 Win32 API，无 Electron、无运行时依赖；单个 `game-magnifier.exe` 即可运行，16ms 定时器约 60fps 刷新，GDI 忙不过来时自动合并帧，不会堆积延迟。

## 功能一览

- 2 倍全屏放大（`zoom = 2.0`）。
- 全局热键 `Ctrl+Alt+Z` 开/关放大镜。
- 系统托盘图标：右键菜单可开关放大镜、查看版本、退出。
- 单实例运行，重复启动会提示“已在运行”。
- 高 DPI 感知（Per-Monitor V2，自动回退到系统 DPI 感知）。
- 版本号在构建时从 `config.json` 内嵌到程序中。

## 使用方法

### 方法一：下载 GitHub Release 版本

1. 前往 GitHub 仓库的 Releases 页面，下载最新版本（如果提供的是压缩包，先解压）。
2. 运行 `game-magnifier.exe`，程序会常驻系统托盘。
3. 进入游戏，按 `Ctrl+Alt+Z` 开启放大镜；再按一次关闭。
4. 移动鼠标或推动手柄左摇杆来移动放大区域。
5. 托盘菜单中的“放大镜 / 软件信息 / 退出”分别用于开关、查看版本和退出程序。

### 方法二：自行编译后运行

1. 安装 Go（版本以 [go.mod](go.mod) 中的声明为准）。
2. 在项目根目录运行 `build.bat`，会生成 `dist\game-magnifier.exe`。
3. 运行 `dist\game-magnifier.exe`，之后的开关放大镜、移动视角等操作与方法一相同。

## 系统要求

- Windows 10 2004 或更高版本（更早的系统不支持排除自身捕获，启动时会给出警告，画面可能异常）。
- 鼠标操作；手柄平移需要系统装有 XInput（`xinput1_4.dll` / `xinput1_3.dll` / `xinput9_1_0.dll`）。

## 构建

```bat
build.bat
```

构建脚本会用 `icon.svg` 生成 `icon.ico`、用 `go tool rsrc` 嵌入图标资源，然后输出 `dist\game-magnifier.exe`。
