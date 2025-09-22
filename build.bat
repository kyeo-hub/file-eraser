@echo off
setlocal

echo 构建文件搜索和删除工具...

REM 针对Windows GUI应用优化构建，避免命令行窗口显示
echo 使用优化参数构建Windows GUI应用程序...
go build -ldflags="-s -w -H windowsgui" -o file-eraser.exe main.go

if %ERRORLEVEL% EQU 0 (
    echo.
    echo 构建成功完成!
    echo 可执行文件: file-eraser.exe
    echo.
    dir file-eraser.exe | findstr "file-eraser.exe"
) else (
    echo.
    echo 构建失败，请检查错误信息。
    exit /b %ERRORLEVEL%
)

echo.
echo 提示: 可以直接运行 file-eraser.exe
pause