package main

import (
	"fmt"
	"os"

	"github.com/YCLstock/blockchain-toolkit/cmd"
	"github.com/joho/godotenv"
)

func main() {
	// 在程式啟動時，嘗試從 .env 檔案載入環境變數
	err := godotenv.Load()
	if err != nil {
		// 如果 .env 文件不存在，godotenv.Load() 不會返回錯誤，所以這裡的錯誤通常是權限或格式問題。
		// 我們只在發生非預期錯誤時印出提示，但程式會繼續執行，以防用戶是透過 OS 環境變數設定的。
		fmt.Fprintf(os.Stderr, "Hint: Error loading .env file: %v. Continuing without it.\n", err)
	}

	cmd.Execute()
}
