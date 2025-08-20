// 檔名: concurrency_main_test.go
package main

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// worker 函式保持不變，它依然是我們的「工人」
func worker(id int, wg *sync.WaitGroup, results chan<- int) {
	defer wg.Done()

	fmt.Printf("工人 %d 號，開始工作...\n", id)
	time.Sleep(time.Second)
	fmt.Printf("工人 %d 號，完成工作！\n", id)

	results <- id * 10
}

// 這就是您提議的、標準的 Go 測試函式
func TestConcurrency(t *testing.T) {
	const numJobs = 5
	results := make(chan int, numJobs)
	var wg sync.WaitGroup

	for i := 1; i <= numJobs; i++ {
		wg.Add(1)
		go worker(i, &wg, results)
	}

	wg.Wait()
	close(results)

	fmt.Println("\n所有工人都已下班！開始驗收成果...")

	// 在測試中，我們可以加一個計數器來驗證結果
	var sum int
	for result := range results {
		fmt.Printf("收到來自傳送帶的成果: %d\n", result)
		sum += result
	}

	// (10 + 20 + 30 + 40 + 50) = 150
	expectedSum := 150
	if sum != expectedSum {
		// 如果結果不對，測試就會失敗
		t.Errorf("成果總和錯誤！預期是 %d, 實際得到 %d", expectedSum, sum)
	} else {
		fmt.Printf("成果驗收完畢！總和: %d，測試通過。\n", sum)
	}
}
