# 依赖检查
WAILS := ~/go/bin/wails
NODE := node
NPM := npm
GO := go

.PHONY: check-deps

check-deps:
	@echo "检查依赖..."
	@command -v $(GO) >/dev/null 2>&1 || { echo "错误: Go 未安装"; exit 1; }
	@command -v $(NODE) >/dev/null 2>&1 || { echo "错误: Node.js 未安装"; exit 1; }
	@command -v $(NPM) >/dev/null 2>&1 || { echo "错误: npm 未安装"; exit 1; }
	@test -f $(WAILS) || { echo "错误: Wails 未安装，请运行: go install github.com/wailsapp/wails/v2/cmd/wails@latest"; exit 1; }
	@echo "✓ Go: $$(go version | cut -d' ' -f3)"
	@echo "✓ Node.js: $$(node --version)"
	@echo "✓ npm: $$(npm --version)"
	@echo "✓ Wails: 已安装"
	@echo "依赖检查通过！"


# 生成模块（wails绑定）
# frontend/src/wailsjs
generate-module: check-deps
	$(WAILS) generate module server


# 构建前端
build-frontend: check-deps
	cd frontend && $(NPM) run build

# 构建应用
build: build-frontend
	$(WAILS) build


# 运行应用
run: build-frontend build
	./build/bin/SSH\ Monitor.app/Contents/MacOS/ssh-monitor

	
# 打包dmg
APP_NAME := SSH Monitor
APP_PATH := build/bin/$(APP_NAME).app
DMG_NAME := ssh-monitor
VERSION := 1.0.0
DMG_PATH := build/bin/$(DMG_NAME)-$(VERSION).dmg
TMP_DMG_DIR := /tmp/$(DMG_NAME)-dmg

dmg: build
	@echo "正在创建DMG安装包..."
	@rm -rf "$(TMP_DMG_DIR)"
	@mkdir -p "$(TMP_DMG_DIR)"
	@cp -R "$(APP_PATH)" "$(TMP_DMG_DIR)/"
	@ln -sf /Applications "$(TMP_DMG_DIR)/Applications"
	@rm -f "$(DMG_PATH)"
	@hdiutil create -volname "$(APP_NAME)" \
		-srcfolder "$(TMP_DMG_DIR)" \
		-ov -format UDZO \
		"$(DMG_PATH)"
	@rm -rf "$(TMP_DMG_DIR)"
	@echo "DMG创建完成: $(DMG_PATH)"


# 打包linux
LINUX_BIN := build/bin/ssh-monitor-$(VERSION)-linux-amd64
LINUX_TAR := build/bin/ssh-monitor-$(VERSION)-linux-amd64.tar.gz

linux: check-deps
	@echo "正在构建Linux版本..."
	$(WAILS) build -platform linux/amd64
	@mkdir -p build/bin/linux
	@cp build/bin/ssh-monitor build/bin/linux/
	@tar -czvf "$(LINUX_TAR)" -C build/bin/linux ssh-monitor
	@rm -rf build/bin/linux
	@echo "Linux版本创建完成: $(LINUX_TAR)"


# 打包windows
WINDOWS_BIN := build/bin/ssh-monitor-$(VERSION)-windows-amd64.exe
WINDOWS_ZIP := build/bin/ssh-monitor-$(VERSION)-windows-amd64.zip

windows: check-deps
	@echo "正在构建Windows版本..."
	$(WAILS) build -platform windows/amd64
	@mkdir -p build/bin/windows
	@cp build/bin/ssh-monitor.exe build/bin/windows/
	@cd build/bin/windows && zip -r "../$(notdir $(WINDOWS_ZIP))" ssh-monitor.exe
	@rm -rf build/bin/windows
	@echo "Windows版本创建完成: $(WINDOWS_ZIP)"