#!/bin/bash

echo "构建文件搜索和删除工具..."

# 针对不同平台构建
if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS
    echo "构建macOS应用程序..."
    go build -ldflags="-s -w" -o file-eraser main.go
elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    # Linux
    echo "构建Linux应用程序..."
    go build -ldflags="-s -w" -o file-eraser main.go
else
    # 默认或其他平台
    echo "构建默认平台应用程序..."
    go build -ldflags="-s -w" -o file-eraser main.go
fi

if [ $? -eq 0 ]; then
    echo ""
    echo "构建成功完成!"
    echo "可执行文件: file-eraser"
    echo ""
    ls -lh file-eraser
else
    echo ""
    echo "构建失败，请检查错误信息。"
    exit 1
fi

echo ""
echo "提示: 可以直接运行 ./file-eraser"