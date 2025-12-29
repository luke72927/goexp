/*
## 使用 sync.WaitGroup 管理 goroutine
Go 可以並行執行多個 goroutine，但有時候需要更加細緻地控制這些 goroutine 的生命週期，例如確保這些 goroutine 都執行完畢並且「優雅地結束」，這需要額外的機制。

在標準函式庫中，sync.WaitGroup 可用以管理多個 goroutine 的同步，確保所有 goroutine 都完成後再繼續執行主程式。

一般情況下，使用 sync.WaitGroup 的 Go 方法啟動 goroutine，並使用 Wait 方法阻塞主要程式，以等待所有 goroutine 完成：
	var wg sync.WaitGroup
	wg.Go(task1)
	wg.Go(task2)
	wg.Wait()

Go 方法新增於 Go 1.25 版本，用於簡化 goroutine 的啟動和 WaitGroup 的管理。無須再手動調用 Add 和 Done 方法，使程式碼更加簡潔且安全。甚至可以在 Go 方法所啟動的 goroutine 中再呼叫 Go 方法，形成巢狀的 goroutine 結構，而不需擔心 WaitGroup 的管理。惟需注意 Go 方法所啟動的 goroutine 不能發生 pannic，否則會導致整個程式崩潰。

Go 方法的參數是沒有參數的函式
	func (wg *WaitGroup) Go(f func())

	若所啟動的 goroutine 需要傳遞參數，可以使用匿名函式包裝：
	wg.Go(func() {
	    task(param1, param2)
	})

*/

package main

import (
	"fmt"
	"sync"
	"time"
)

func goroutine_waitgroup() {
	// 宣告 sync.WaitGroup 型別變數
	var wg sync.WaitGroup

	// 使用 Go 方法啟動 job1、job2、job_x 等 3 個 goroutine
	// 其中 job2 和 job_x 以匿名函式包裝以傳遞參數
	// job2 傳遞的是 sync.WaitGroup 型別變數 wg 的指標，以便在 job2 中再啟動巢狀 goroutine
	// job_x 傳遞的是字串 "main"，以標示是由主要程式所呼叫
	wg.Go(job1)
	wg.Go(func() { job2(&wg) })
	wg.Go(func() { job_x("main") })

	// 阻塞主要程序等待所有 goroutine 完成
	wg.Wait()
	fmt.Println("All jobs Done")

}

func job1() {
	fmt.Println("Enter job-1")
	time.Sleep(5 * time.Second) // 模擬並行執行工作延時
	fmt.Println("job-1 Done")
}

func job2(wgrp *sync.WaitGroup) {
	fmt.Println("Enter job-2")
	time.Sleep(7 * time.Second) // 模擬並行執行工作延時
	// 在 job2 中再啟動一個巢狀 goroutine，執行 job_x 函式，並傳遞字串參數 "job-2"，標示是由 job2 所呼叫
	wgrp.Go(func() {
		job_x("job-2")
	})
	fmt.Println("job-2 Done")
}

func job_x(s string) {
	fmt.Printf("Enter job-S, called by %s\n", s)
	time.Sleep(3 * time.Second) // 模擬並行執行工作延時
	fmt.Printf("job-S (%s) Done\n", s)
}

/*
## 執行結果範例
Enter job-S, called by main
Enter job-2
Enter job-1
job-S (main) Done
job-1 Done
job-2 Done
Enter job-S, called by job-2
job-S (job-2) Done
All jobs Done

## 解析
sync.WaitGroup 管理了整個程式所有的 goroutine，包括由 job2 所啟動的巢狀 goroutine，注意由 job2 所啟動所啟動的 job_x 也被 WaitGroup 所追蹤，即使當時由主程式所呼叫 3 個 goroutine 皆已執行完畢，wg.Wait 方法仍保持阻塞，直到在所有 goroutine 都完成後才繼續執行後續的主要程式碼，輸出 "All jobs Done"。
*/
