# Makefile for batchTransfer project

# 项目名称
PROJECT_NAME := batchTransfer

# 可执行文件名
BINARY_NAME := $(PROJECT_NAME)

# Go 相关变量
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOTOOL := $(GOCMD) tool

# 构建参数
LDFLAGS := -ldflags "-s -w"
BUILD_FLAGS := -v

# 目标平台
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

# 输出目录
BUILD_DIR := build
DIST_DIR := dist

# 默认目标
.DEFAULT_GOAL := build

# 帮助信息
.PHONY: help
help: ## 显示帮助信息
	@echo "可用的 make 命令:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# 构建项目
.PHONY: build
build: ## 构建项目
	@echo "构建 $(PROJECT_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .

# 构建并运行
.PHONY: run
run: build ## 构建并运行项目
	@echo "运行 $(PROJECT_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

# 清理构建文件
.PHONY: clean
clean: ## 清理构建文件
	@echo "清理构建文件..."
	$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@rm -rf $(DIST_DIR)
	@rm -f $(BINARY_NAME)

# 测试
.PHONY: test
test: ## 运行测试
	@echo "运行测试..."
	$(GOTEST) -v ./...

# 测试覆盖率
.PHONY: test-coverage
test-coverage: ## 运行测试并生成覆盖率报告
	@echo "运行测试并生成覆盖率报告..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOTOOL) cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

# 格式化代码
.PHONY: fmt
fmt: ## 格式化代码
	@echo "格式化代码..."
	$(GOTOOL) fmt ./...

# 代码检查
.PHONY: vet
vet: ## 代码检查
	@echo "代码检查..."
	$(GOTOOL) vet ./...

# 依赖管理
.PHONY: deps
deps: ## 下载依赖
	@echo "下载依赖..."
	$(GOGET) -v -t -d ./...

# 整理依赖
.PHONY: tidy
tidy: ## 整理 go.mod 文件
	@echo "整理依赖..."
	$(GOMOD) tidy

# 验证依赖
.PHONY: verify
verify: ## 验证依赖
	@echo "验证依赖..."
	$(GOMOD) verify

# 编译 Linux 二进制
.PHONY: build-linux
build-linux: ## 编译 Linux 二进制文件
	@echo "编译 Linux 二进制文件..."
	@mkdir -p $(DIST_DIR)
	
	# Linux AMD64
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 .
	# Linux ARM64
	GOOS=linux GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 .
	
	@echo "Linux 二进制编译完成，文件保存在 $(DIST_DIR) 目录"

# 交叉编译
.PHONY: build-all
build-all: ## 交叉编译到多个平台
	@echo "交叉编译到多个平台..."
	@mkdir -p $(DIST_DIR)
	
	# Linux
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 .
	GOOS=linux GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 .
	
	# Windows
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe .
	GOOS=windows GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-windows-arm64.exe .
	
	# macOS
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 .
	
	@echo "交叉编译完成，文件保存在 $(DIST_DIR) 目录"

# 安装
.PHONY: install
install: build ## 安装到系统
	@echo "安装 $(PROJECT_NAME)..."
	@cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/$(BINARY_NAME)
	@echo "安装完成，可以使用 $(BINARY_NAME) 命令"

# 卸载
.PHONY: uninstall
uninstall: ## 从系统卸载
	@echo "卸载 $(PROJECT_NAME)..."
	@rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "卸载完成"

# 开发模式（监听文件变化并自动重新构建）
.PHONY: dev
dev: ## 开发模式（需要安装 air）
	@echo "启动开发模式..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "请先安装 air: go install github.com/cosmtrek/air@latest"; \
		exit 1; \
	fi

# 生成 air 配置文件
.PHONY: air-init
air-init: ## 生成 air 配置文件
	@echo "生成 air 配置文件..."
	@if command -v air > /dev/null; then \
		air init; \
	else \
		echo "请先安装 air: go install github.com/cosmtrek/air@latest"; \
		exit 1; \
	fi

# 检查代码质量
.PHONY: lint
lint: fmt vet ## 检查代码质量
	@echo "代码质量检查完成"

# 完整构建流程
.PHONY: all
all: clean deps tidy lint test build ## 完整构建流程
	@echo "完整构建流程完成"

# 发布准备
.PHONY: release
release: clean build-all ## 准备发布
	@echo "发布准备完成，文件在 $(DIST_DIR) 目录"

# 显示项目信息
.PHONY: info
info: ## 显示项目信息
	@echo "项目信息:"
	@echo "  项目名称: $(PROJECT_NAME)"
	@echo "  可执行文件: $(BINARY_NAME)"
	@echo "  Go 版本: $(shell go version)"
	@echo "  操作系统: $(GOOS)"
	@echo "  架构: $(GOARCH)"
	@echo "  构建目录: $(BUILD_DIR)"
	@echo "  发布目录: $(DIST_DIR)"

# 检查依赖更新
.PHONY: deps-check
deps-check: ## 检查依赖更新
	@echo "检查依赖更新..."
	$(GOTOOL) list -u -m all

# 更新依赖
.PHONY: deps-update
deps-update: ## 更新依赖
	@echo "更新依赖..."
	$(GOTOOL) get -u ./...
	$(GOMOD) tidy

# 生成文档
.PHONY: docs
docs: ## 生成文档
	@echo "生成文档..."
	@if command -v godoc > /dev/null; then \
		godoc -http=:6060; \
	else \
		echo "请先安装 godoc: go install golang.org/x/tools/cmd/godoc@latest"; \
		exit 1; \
	fi 