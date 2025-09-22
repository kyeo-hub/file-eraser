package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("File Eraser - 文件搜索和删除工具")
	// 扩大窗口尺寸
	myWindow.Resize(fyne.NewSize(800, 600))

	// 创建搜索框
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("输入文件名进行模糊搜索...")

	// 创建目录选择框
	directoryEntry := widget.NewEntry()
	directoryEntry.SetPlaceHolder("选择或输入要搜索的目录...")
	currentDir, _ := os.Getwd()
	directoryEntry.SetText(currentDir)

	// 目录选择按钮
	selectDirButton := widget.NewButton("选择目录", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(fmt.Errorf("选择目录出错: %v", err), myWindow)
				return
			}
			if uri != nil {
				directoryEntry.SetText(uri.Path())
			}
		}, myWindow)
	})

	// 存储搜索结果
	var searchResults []string

	// 跟踪选中项的索引集合（支持多选）
	selectedItems := make(map[int]bool)

	// 创建搜索结果列表
	list := widget.NewList(
		func() int {
			return len(searchResults)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(widget.NewCheck("", nil), widget.NewLabel(""))
		},
		func(id widget.ListItemID, item fyne.CanvasObject) {
			if id < len(searchResults) {
				hbox := item.(*fyne.Container)
				check := hbox.Objects[0].(*widget.Check)
				label := hbox.Objects[1].(*widget.Label)
				
				label.SetText(searchResults[id])
				check.SetChecked(selectedItems[id])
			}
		})

	// 为列表添加Tapped事件处理，实现点击切换选择状态
	list.OnSelected = func(id widget.ListItemID) {
		// 切换选中状态
		if selectedItems[int(id)] {
			delete(selectedItems, int(id))
		} else {
			selectedItems[int(id)] = true
		}
		// 取消列表的默认选中状态
		list.Unselect(id)
		// 刷新列表以更新复选框状态
		list.Refresh()
	}

	// 更新列表函数
	updateList := func() {
		list.Refresh()
	}

	// 全选按钮
	selectAllButton := widget.NewButton("全选", func() {
		// 选中所有项目
		for i := 0; i < len(searchResults); i++ {
			selectedItems[i] = true
		}
		updateList()
	})

	// 取消全选按钮
	deselectAllButton := widget.NewButton("取消全选", func() {
		// 清空选中项
		selectedItems = make(map[int]bool)
		updateList()
	})

	// 搜索按钮事件
	searchButton := widget.NewButton("搜索", func() {
		keyword := searchEntry.Text
		searchDir := directoryEntry.Text
		if keyword == "" {
			dialog.ShowInformation("提示", "请输入搜索关键字", myWindow)
			return
		}

		if searchDir == "" {
			dialog.ShowInformation("提示", "请输入或选择要搜索的目录", myWindow)
			return
		}

		// 检查目录是否存在
		if _, err := os.Stat(searchDir); os.IsNotExist(err) {
			dialog.ShowInformation("提示", "指定的目录不存在，请输入有效的目录路径", myWindow)
			return
		}

		// 清空之前的结果
		searchResults = []string{}

		// 记录搜索开始时间
		startTime := time.Now()

		// 添加一个计数器限制搜索结果数量，提高响应速度
		count := 0
		maxResults := 1000 // 限制最多显示1000个结果

		// 遍历目录查找匹配的文件
		err := filepath.Walk(searchDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // 忽略错误继续搜索
			}

			// 只处理文件，不处理目录，并且限制结果数量
			if !info.IsDir() && count < maxResults {
				// 模糊匹配文件名
				if strings.Contains(strings.ToLower(info.Name()), strings.ToLower(keyword)) {
					relPath, _ := filepath.Rel(searchDir, path)
					searchResults = append(searchResults, relPath)
					count++
				}
			}
			return nil
		})

		// 计算搜索耗时
		duration := time.Since(startTime)

		if err != nil {
			dialog.ShowError(fmt.Errorf("搜索过程中发生错误: %v", err), myWindow)
			return
		}

		// 清空选中项
		selectedItems = make(map[int]bool)

		// 更新列表显示
		updateList()

		if len(searchResults) == 0 {
			dialog.ShowInformation("搜索结果", "未找到匹配的文件", myWindow)
		} else if len(searchResults) == maxResults {
			dialog.ShowInformation("搜索结果", fmt.Sprintf("找到匹配的文件%d个（结果已限制在%d个以内），耗时: %v", len(searchResults), maxResults, duration), myWindow)
		} else {
			dialog.ShowInformation("搜索结果", fmt.Sprintf("找到匹配的文件%d个，耗时: %v", len(searchResults), duration), myWindow)
		}
	})

	// 删除按钮
	deleteButton := widget.NewButton("删除选中文件", func() {
		// 检查是否有选中的文件
		if len(selectedItems) == 0 {
			dialog.ShowInformation("提示", "请先选择要删除的文件", myWindow)
			return
		}

		// 确认删除
		confirmDialog := dialog.NewConfirm("确认删除", fmt.Sprintf("确定要删除选中的 %d 个文件吗？这些文件将被直接删除且不会进入回收站！", len(selectedItems)),
			func(confirmed bool) {
				if confirmed {
					searchDir := directoryEntry.Text
					deletedCount := 0
					errors := []string{}

					// 创建一个按索引排序的切片，从高到低排序，以便从后往前删除
					indices := make([]int, 0, len(selectedItems))
					for idx := range selectedItems {
						indices = append(indices, idx)
					}

					// 简单的降序排序
					for i := 0; i < len(indices)-1; i++ {
						for j := i + 1; j < len(indices); j++ {
							if indices[i] < indices[j] {
								indices[i], indices[j] = indices[j], indices[i]
							}
						}
					}

					// 删除文件
					for _, idx := range indices {
						if idx >= 0 && idx < len(searchResults) {
							fileToDelete := searchResults[idx]
							fullPath := filepath.Join(searchDir, fileToDelete)

							// 删除文件
							err := os.Remove(fullPath)
							if err != nil {
								errors = append(errors, fmt.Sprintf("%s: %v", fileToDelete, err))
							} else {
								// 从结果列表中移除（从后往前删除，索引不会影响前面的元素）
								searchResults = append(searchResults[:idx], searchResults[idx+1:]...)
								deletedCount++
							}
						}
					}

					// 清空选中项
					selectedItems = make(map[int]bool)

					// 更新列表
					updateList()

					// 显示结果
					if len(errors) > 0 {
						dialog.ShowInformation("删除完成", fmt.Sprintf("成功删除 %d 个文件，%d 个文件删除失败:\n%s", deletedCount, len(errors), strings.Join(errors, "\n")), myWindow)
					} else {
						dialog.ShowInformation("成功", fmt.Sprintf("成功删除 %d 个文件", deletedCount), myWindow)
					}
				}
			}, myWindow)
		confirmDialog.Show()
	})

	// 布局
	dirContainer := container.NewBorder(nil, nil, selectDirButton, nil, directoryEntry)
	buttonsContainer := container.NewHBox(searchButton, selectAllButton, deselectAllButton)
	content := container.NewBorder(
		container.NewVBox(dirContainer, searchEntry, buttonsContainer),
		deleteButton,
		nil,
		nil,
		list)

	myWindow.SetContent(content)
	myWindow.ShowAndRun()
}