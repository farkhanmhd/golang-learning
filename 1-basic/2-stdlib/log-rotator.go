//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func WriteLogLine(logPath string, maxSizeBytes int64, message string) error {
	fileInfo, err := os.Stat(logPath)
	var fileSize int64 = 0

	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
	} else {
		fileSize = fileInfo.Size()
	}

	if fileSize > maxSizeBytes {
		ext := filepath.Ext(logPath)
		nameWithoutExt := strings.TrimSuffix(logPath, ext)
		rotatedName := fmt.Sprintf("%s.%d%s", nameWithoutExt, time.Now().UnixNano(), ext)

		if err := os.Rename(logPath, rotatedName); err != nil {
			return fmt.Errorf("failed to rotate log: %w", err)
		}
	}

	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)

	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	defer file.Close()

	writer := bufio.NewWriter(file)

	if _, err := writer.WriteString(message + "\n"); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush buffer: %w", err)
	}

	return nil
}

func main() {
	const logFile = "app.log"
	defer os.Remove(logFile)

	for i := 1; i <= 5; i++ {
		msg := fmt.Sprintf("Log entry #%d: system status is nominal", i)
		if err := WriteLogLine(logFile, 50, msg); err != nil {
			fmt.Printf("Error: %v\n", err)
		}

		time.Sleep(10 * time.Millisecond)
	}

	fmt.Println("Done writing logs. Check directory for rotated files.")
}
