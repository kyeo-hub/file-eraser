# 文件搜索和删除工具 (File Eraser)
![程序截图](./images/screenshot.png)

一个使用 Go 和 Fyne 构建的跨平台桌面应用程序，用于在指定目录中搜索文件并支持批量删除。

## 功能特性

- 指定目录搜索文件（支持手动输入或选择目录）
- 模糊文件名搜索
- 多文件选择和批量删除
- 全选/取消全选功能
- 跨平台支持（Windows/macOS/Linux）

## 重要说明

该工具执行的是**直接删除操作**，被删除的文件**不会进入回收站**，而是直接从文件系统中移除。请谨慎使用，删除前确保已确认要删除的文件。

## 使用方法

1. 运行应用程序
2. 选择或输入要搜索的目录
3. 输入搜索关键字
4. 点击"搜索"按钮
5. 在结果列表中选择要删除的文件（支持多选）
6. 点击"删除选中文件"按钮执行删除操作

## 构建

### 本地构建

```bash
# Windows
go build -ldflags="-s -w -H windowsgui" -o file-eraser.exe main.go

# macOS/Linux
go build -ldflags="-s -w" -o file-eraser main.go
```

### 自动构建

该项目配置了 GitHub Actions，当推送标签时会自动构建并发布。

## 依赖

- Go 1.24.4
- Fyne v2.6.3

## 许可证

MIT