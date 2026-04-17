package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var (
	logFile *os.File
	mutex   sync.Mutex
)

// 初始化日志文件
func InitLog(filePath string) {
	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("初始化日志失败", err)
		return
	}
	logFile = f
}

// 信息日志
func InfoLog(format string, v ...interface{}) {
	writeLog("INFO", format, v...)
} 

// 错误日志
func ErrorLog(format string, v ...interface{}) {
	writeLog("ERROR", format, v...)
}

// 写入日志
func writeLog(level, format string, v ...interface{}) {
	mutex.Lock()
	defer mutex.Unlock()

	// 日志格式：[时间][级别]内容
	logLine := fmt.Sprintf("[%s] [%s] %s\n", 
	time.Now().Format("2006-01-02 15:04:05"), 
	level, 
	fmt.Sprintf(format, v...),
    )
	
	// 打印到控制台
	fmt.Print(logLine)

	// 写入日志
	if logFile != nil {
		_, err := logFile.WriteString(logLine)
		if err != nil {
			fmt.Println("写入日志文件失败: ", err)
		}
	}
}