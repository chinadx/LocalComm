# LocalComm - 局域网通讯与文件共享

跨平台局域网通讯软件，支持设备自动发现、文本消息、图片传输和文件传输（带断点续传）。

## 技术栈

- **后端**: Go (网络通信、文件传输)
- **前端**: React + TypeScript + Tailwind CSS
- **桌面框架**: Wails v2 (打包为原生桌面应用)
- **协议**: UDP 设备发现 + TCP 消息通信 + HTTP 文件传输

## 环境要求

### 通用依赖
- **Go** >= 1.21: [下载地址](https://go.dev/dl/)
- **Node.js** >= 18: [下载地址](https://nodejs.org/)
- **Wails CLI** >= v2.9: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

### macOS 额外依赖
- Xcode Command Line Tools: `xcode-select --install`

### Windows 额外依赖
- WebView2 (Windows 10/11 已内置)
- GCC (用于 CGO): 推荐安装 [MSYS2](https://www.msys2.org/)

## 安装步骤

```bash
# 1. 安装 Go
# macOS
brew install go

# Windows (使用 scoop)
scoop install go

# 2. 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 3. 验证安装
wails doctor

# 4. 安装项目依赖
cd LocalComm
make install-deps
```

## 开发与构建

```bash
# 开发模式（热重载）
make dev

# 构建当前平台
make build

# 构建 Windows 版本
make build-windows

# 构建 macOS 版本
make build-macos

# 清理
make clean
```

构建产物位于 `build/bin/` 目录。

## 功能说明

### 设备自动发现
- 使用 UDP 广播自动发现局域网内运行本软件的其他设备
- 心跳间隔 3 秒，超时 10 秒自动标记离线

### 文本通讯
- 选择在线设备即可发送文本消息
- 支持 Enter 发送，Shift+Enter 换行

### 图片传输
- 支持发送图片文件（JPG、PNG、GIF、WebP 等）
- 接收端可预览图片

### 文件传输
- 支持任意类型和大文件传输
- 实时显示传输进度
- 支持断点续传（基于 HTTP Range/Content-Range）
- 接收文件默认保存在桌面 `LocalComm` 文件夹

## 网络端口

| 端口 | 协议 | 用途 |
|------|------|------|
| 37777 | UDP | 设备发现广播 |
| 37778 | TCP | 消息通信 |
| 37779 | HTTP | 文件传输 |

> 注意：请确保防火墙允许以上端口的通信。

## 项目结构

```
LocalComm/
├── main.go                    # Wails 入口
├── app.go                     # 前后端桥接层
├── wails.json                 # Wails 配置
├── Makefile                   # 构建脚本
├── backend/
│   ├── discovery/             # UDP 设备发现
│   ├── messaging/             # TCP 消息通信
│   ├── filetransfer/          # HTTP 文件传输
│   └── model/                 # 数据模型
└── frontend/
    └── src/
        ├── components/        # React 组件
        ├── hooks/             # 自定义 Hooks
        └── types/             # TypeScript 类型
```

## 许可证

MIT License
