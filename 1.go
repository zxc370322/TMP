package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func changeFileTimeWindows(filename string, newTime time.Time) error {
	filename16, _ := syscall.UTF16PtrFromString(filename)

	h, err := syscall.CreateFile(
		filename16,
		syscall.FILE_WRITE_ATTRIBUTES,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil,
		syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(h)

	newFiletime := syscall.NsecToFiletime(newTime.UnixNano())

	err = syscall.SetFileTime(h, &newFiletime, &newFiletime, &newFiletime)
	if err != nil {
		return err
	}

	return nil
}

func main() {
	var input string
	fmt.Println("The function is to modify the creation date of all contents")
	fmt.Println("in the current directory to a specified date.")
	fmt.Print("Please input YYYY-MM-DDTHH:mm:ssZ date: ")
	fmt.Scanln(&input)

	targetDate, err := time.Parse(time.RFC3339, input)
	if err != nil {
		fmt.Printf("Invalid date format: %v. Please use YYYY-MM-DDTHH:mm:ssZ format.\n", err)
		return
	}
	exePath, err := os.Executable()
	if err != nil {
		fmt.Println("Error getting executable path:", err)
		return
	}
	dir := filepath.Dir(exePath)
	files, err := os.ReadDir(dir)
	if err != nil {
		fmt.Printf("Error reading current directory: %v\n", err)
		return
	}
	fmt.Printf("out dir %s", dir)
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		filename := file.Name()
		err := changeFileTimeWindows(dir+"\\"+filename, targetDate)
		if err != nil {
			fmt.Printf("Failed to modify creation time for %s: %v\n", filename, err)
			continue
		}

		fmt.Printf("Successfully modified creation time for %s\n", filename)
	}
	fmt.Scanln()
}
