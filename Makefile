.PHONY: dev build build-windows build-macos clean

# 开发模式（热重载）
dev:
	cd frontend && npm install && cd ..
	wails dev

# 构建当前平台
build:
	cd frontend && npm install && cd ..
	wails build

# 构建 Windows 版本（需在 macOS 上交叉编译或 Windows 上执行）
build-windows:
	cd frontend && npm install && cd ..
	wails build -platform windows/amd64

# 构建 macOS 版本
build-macos:
	cd frontend && npm install && cd ..
	wails build -platform darwin/universal

# 仅构建前端
frontend-build:
	cd frontend && npm install && npm run build

# 清理构建产物
clean:
	rm -rf build/bin
	rm -rf frontend/dist
	rm -rf frontend/node_modules

# 安装依赖
install-deps:
	cd frontend && npm install
	go mod tidy
