# XboxOverlay

轻量级 Windows 游戏内 **Xbox 手柄实时悬浮显示工具**（纯 Go + 原生 Win32 / XInput，单文件免安装，零外部依赖）。

![效果预览](./preview.png)

## 直接下载使用
点击这里直接下载 Windows 64 位单文件版：👉 **[下载 XboxOverlay.exe](https://github.com/ruaix/xbox-overlay/raw/main/XboxOverlay.exe)**

无需安装、无需 OBS、无需浏览器，下载后双击即可运行。

## 核心特性
- **真·像素级透明背景 + 始终置顶 + 鼠标穿透**：默认左键自由拖动摆放位置，右键手柄或右下角系统托盘图标可打开完整中文菜单。
- **游戏内 60 FPS 实时同步**：直接读取系统只读 XInput 接口，切进游戏窗口也能流畅响应；不注入游戏进程、不挂钩子，不影响反作弊。
- **三套外观主题**：白色经典、黑色磨砂、极简半透明。
- **丰富自定义选项**：
  - 60% ～ 150% 缩放、整体透明度调节
  - 可选开启底部「按键历史（连招条）」
  - 摇杆防漂移死区（0% / 5% / 8% / 15%）
  - 自动识别或手动指定玩家 1～4 槽位
  - 配置自动保存于同目录 `config.json`（绿色便携，不写注册表）

## 全局快捷键
| 快捷键 | 功能 |
| :--- | :--- |
| `Ctrl + Shift + L` | 锁定位置（开启/关闭鼠标穿透，游戏内防误触） |
| `Ctrl + Shift + H` | 一键隐藏 / 显示悬浮手柄 |

## 使用注意事项
1. 游戏画面设置请使用 **无边框窗口（Borderless）** 或 **窗口化**（独占全屏模式下 Windows 会将普通置顶窗口压在游戏下方）。
2. 若游戏以管理员身份运行，请同样右键 `XboxOverlay.exe` 选择「以管理员身份运行」。
3. 未签名的开源 `.exe` 首次打开时如弹出 Windows SmartScreen 提示，点击「更多信息 → 仍要运行」即可。

## 从源码编译（Windows 64 位）
需要 Go 1.24+：

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-H=windowsgui -s -w" -o XboxOverlay.exe ./cmd/xbox-overlay
```
