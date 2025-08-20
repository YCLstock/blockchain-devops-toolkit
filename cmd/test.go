package cmd

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/spf13/cobra"
)

// 參數變數保持不變
var (
	rpcURL      string
	requests    int
	concurrency int
)

// 定義一個結構體，用來存放單次請求的結果
type requestResult struct {
	success  bool
	duration time.Duration
}

// testCmd represents the test command
var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Performs a load test on a blockchain RPC endpoint",
	Long: `Sends a specified number of requests with a given concurrency level
to an RPC endpoint and reports the performance statistics.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("--- RPC 壓力測試工具 ---")
		fmt.Printf("目標 URL: %s\n", rpcURL)
		fmt.Printf("總請求次數: %d\n", requests)
		fmt.Printf("並發數 (工人數量): %d\n", concurrency)
		fmt.Println("--------------------------")
		fmt.Println("測試開始...")

		// --- 核心併發邏輯開始 ---

		// 創建一個 channel (傳送帶)，用來接收所有工人的工作成果
		results := make(chan requestResult, requests)
		// 創建一個 WaitGroup (點名器)
		var wg sync.WaitGroup

		// 記錄測試開始時間
		startTime := time.Now()

		// 派出所有工人
		for i := 0; i < requests; i++ {
			wg.Add(1) // 點名器加一
			// 派出 goroutine 工人
			go func() {
				defer wg.Done() // 確保工作完成後，點名器會減一

				// 記錄單次請求的開始時間
				reqStartTime := time.Now()

				// 建立連線並請求區塊高度
				client, err := ethclient.Dial(rpcURL)
				if err != nil {
					// 如果連線失敗，將失敗結果放入傳送帶
					results <- requestResult{success: false, duration: time.Since(reqStartTime)}
					return
				}

				_, err = client.BlockNumber(context.Background())
				if err != nil {
					// 如果請求失敗，將失敗結果放入傳送帶
					results <- requestResult{success: false, duration: time.Since(reqStartTime)}
					return
				}

				// 如果成功，將成功結果放入傳送帶
				results <- requestResult{success: true, duration: time.Since(reqStartTime)}
			}()

			// 為了避免瞬間把伺服器打掛，我們稍微控制一下派出工人的速度
			// 每派出 concurrency 個工人，就等待一下
			if (i+1)%concurrency == 0 {
				time.Sleep(10 * time.Millisecond)
			}
		}

		// 等待所有工人下班
		wg.Wait()
		// 關閉傳送帶
		close(results)

		// --- 統計與報告 ---

		totalDuration := time.Since(startTime)
		var successCount, failCount int
		var totalResponseTime time.Duration

		// 從傳送帶上取出所有成果並統計
		for result := range results {
			if result.success {
				successCount++
				totalResponseTime += result.duration
			} else {
				failCount++
			}
		}

		fmt.Println("\n--- 測試報告 ---")
		fmt.Printf("總耗時: %.2f 秒\n", totalDuration.Seconds())
		fmt.Printf("總請求數: %d\n", requests)
		fmt.Printf("成功請求: %d\n", successCount)
		fmt.Printf("失敗請求: %d\n", failCount)

		if successCount > 0 {
			avgResponseTime := totalResponseTime / time.Duration(successCount)
			tps := float64(successCount) / totalDuration.Seconds()
			fmt.Printf("平均響應時間: %v\n", avgResponseTime)
			fmt.Printf("每秒交易數 (TPS): %.2f\n", tps)
		}
		fmt.Println("------------------")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(testCmd)
	testCmd.Flags().StringVarP(&rpcURL, "url", "u", "", "The RPC endpoint URL to test")
	testCmd.MarkFlagRequired("url")
	testCmd.Flags().IntVarP(&requests, "requests", "r", 100, "Total number of requests to send")
	testCmd.Flags().IntVarP(&concurrency, "concurrency", "c", 10, "Number of concurrent requests (workers)")
}
