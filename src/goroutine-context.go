/*
## 使用 context 套件管理 goroutine
Go 可以並行執行多個 goroutine，但有時候需要更加細緻地控制這些 goroutine 的生命週期，例如在特定條件下（例如使用者取消操作）中止它們的執行，這需要額外的機制。

在標準函式庫中，context 套件主要用於管理程式中請求（例如對於伺服器或資料庫的請求）的生命週期，並可在多個 goroutine 之間傳遞「取消訊號」或「截止時間」，主要應用包括：
- 透過 context.WithCancel 函式建立一個可取消的 Context，當呼叫 cancel() 時，所有使用該 Context 的 goroutine 都會收到通知並結束。
- 使用 context.WithTimeout 函式，或 context.WithDeadline 函式設定任務的逾時或截止時間，避免 goroutine 陷入無限等待。

注意：Context 本身不會主動取消 goroutine 的執行，而是提供一個機制讓 goroutine 可以監聽取消訊號並自行結束。因此，使用 Context 的 goroutine 需要定期檢查 Context 的狀態（例如透過 Done() 方法）以決定是否應該自行結束執行。

## context.Context 介面
context.Context 介面是 context 套件的核心，定義了用來管理 goroutine 生命週期、傳遞取消訊號、截止時間以及請求範圍資料的方法。這個介面使得在多個 goroutine 之間共享狀態變得簡單且一致。介面定義大致如下：
	type Context interface {
		Deadline() (deadline time.Time, ok bool)	// 回傳 Context 的截止時間（若有），ok == true 表示有設定截止時間
		Done() <-chan struct{}						// 回傳一個 channel，當 Context 被取消或截止時間到達時會關閉
													// 可透過監聽此 channel 來得知 Context 是否被取消
		Err() error									// 回傳取消的原因
													// context.Canceled（因故被取消）或 context.DeadlineExceeded（逾時）
		Value(key any) any							// 根據 key 回傳與 Context 關聯的值，例如 request ID 等請求範圍資料
	}

## context.Background 函式
	func Background() Context

context.Background 函式會回傳一個空的 Context，這個 Context 通常用作其他 Context 的父 Context。它不包含任何取消訊號、截止時間或值，適合用於程式的主要入口點，作為整個應用程式的根基，然後再透過 WithCancel、WithTimeout 或 WithDeadline 等函式建立子 Context 來控制生命週期。

## context.WithCancel
	func WithCancel(parent Context) (ctx Context, cancel CancelFunc)

context.WithCancel 函式會回傳一個新的子 Context 和一個取消函式。當呼叫取消函式時，所有使用該 Context 的 goroutine 都會收到通知並結束。呼叫 context.WithCancel 函式時需要傳入一個父 Context，例如 context.Background()。

注意 1：由於 Context 可能會占用一些資源，即使未發生須手動中止的情形，亦應在相關的操作執行完畢後，隨即呼叫取消函式以釋放相關資源。
注意 2：父 Context 一旦被取消（或逾時），其所有衍生的子 Context 也會自動被取消。

## context.WithTimeout 與 context.WithDeadline
	func WithTimeout(parent Context, timeout time.Duration) (Context, CancelFunc)
	func WithDeadline(parent Context, d time.Time) (Context, CancelFunc)

context.WithTimeout 和 context.WithDeadline 函式分別用於建立具有逾時或截止時間的子 Context，同時回傳一個取消函式。當所設定的逾時或截止時間到達時，Context 會自動被取消，並通知所有使用該 Context 的 goroutine 結束。除此之外，亦可視需要在逾時或截止時間到達前呼叫取消函式手動取消 Context。這兩個函式同樣需要傳入一個父 Context，例如 context.Background()。

context.WithTimeout 與 context.WithDeadline 的差異，在於前者是以從當前時刻起算的持續時間（time.Duration）來設定逾時，而後者則是以特定的時間點（time.Time）來設定截止時間。

注意 1：由於 Context 可能會占用一些資源，即使未發生逾時或超時的情形，亦應在相關的操作執行完畢後，隨即呼叫取消函式以釋放相關資源。
注意 2：父 Context 一旦被取消（或逾時），其所有衍生的子 Context 也會自動被取消。
*/

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func goroutine_context() {
	// 宣告 sync.WaitGroup 變數
	var wg sync.WaitGroup

	// 建立一個可取消的 Context（為便於識別，在後續的註解稱之為 Context-C），並取得取消函式
	// 建立一個設有 5 秒 timeout 的 Context（為便於識別，在後續的註解稱之為 Context-T），並取得取消函式
	// 養成好習慣，用 defer 陳述式確保在函式結束時呼叫取消函式（重複呼叫並不會有負面效應）以釋放系統資源
	c_ctx, c_cancel := context.WithCancel(context.Background())
	t_ctx, t_cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer c_cancel()
	defer t_cancel()

	// 啟動兩個無限迴圈的工作 goroutine
	// 其中一個傳入可取消的 Context-C，另一個傳入設有 timeout 的 Context-T
	wg.Go(func() { inf_job(c_ctx, 1) })
	wg.Go(func() { inf_job(t_ctx, 2) })

	// 啟動另一個 goroutine，將會遞迴啟動數個下層 goroutine
	// 傳入可取消的 Context-C，第二個參數傳入 0 代表是頂層的 goroutine
	wg.Go(func() { rec_job(c_ctx, 0) })

	// 主程式等待 3 秒鐘後，呼叫取消函式以取消 Context-C
	time.Sleep(3 * time.Second)
	fmt.Printf("%v: Context_with_Cancel - Cancelling.\n", time.Now().Format(time.TimeOnly))
	c_cancel()

	// 等待所有工作 goroutine 結束
	wg.Wait()
	fmt.Printf("%v: All jobs done.\n", time.Now().Format(time.TimeOnly))

}

func inf_job(ctx context.Context, jobID int) {
	fmt.Printf("%v: Job %d is running\n", time.Now().Format(time.TimeOnly), jobID)
	for {
		// 模擬進行一個沒完沒了的工作
		// 定期（大約每隔 1 秒）檢查 Context 是否被取消
		time.Sleep(time.Second)
		select {
		case <-ctx.Done():
			// 接獲停止信號，印出取消原因並結束工作
			fmt.Printf("%v: Job %d cancelled: %v\n", time.Now().Format(time.TimeOnly), jobID, ctx.Err())
			return
		default:
			// 未接獲停止信號，繼續執行工作
		}
	}
}

func rec_job(ctx context.Context, jobLV int) {
	fmt.Printf("%v: Recursive Job (Level %d) is running\n", time.Now().Format(time.TimeOnly), jobLV)

	// 以傳入的 ctx 為父 Context，衍生一個可取消的子 Context，並取得取消函式
	// 以 defer 陳述式確保在函式結束時呼叫取消函式（重複呼叫並不會有負面效應）以釋放系統資源
	rec_ctx, rec_cancel := context.WithCancel(ctx)
	defer rec_cancel()

	// 若傳入的參數 jobLV 大於 -3，則啟動下層的巢狀 goroutine
	if jobLV > -3 {
		go rec_job(rec_ctx, jobLV-1)
	}

	select {
	case <-ctx.Done():
		// 接獲停止信號，印出取消原因並結束工作
		fmt.Printf("%v: Recursive Job (Level %d) cancelled: %v\n", time.Now().Format(time.TimeOnly), jobLV, ctx.Err())
	case <-time.After(30 * time.Second):
		// 設定在 30 秒的超時，這遠超過主程式設定呼叫取消函式的時間
		// 所以實際上此節不可能被執行
		fmt.Printf("%v: Recursive Job (Level %d) done.\n", time.Now().Format(time.TimeOnly), jobLV)
	}
}

/*
## 執行結果範例
17:36:17: Recursive Job (Level 0) is running
17:36:17: Job 2 is running
17:36:17: Recursive Job (Level -1) is running
17:36:17: Recursive Job (Level -2) is running
17:36:17: Recursive Job (Level -3) is running
17:36:17: Job 1 is running
17:36:20: Context_with_Cancel - Cancelling.
17:36:20: Recursive Job (Level -3) cancelled: context canceled
17:36:20: Recursive Job (Level -2) cancelled: context canceled
17:36:20: Recursive Job (Level -1) cancelled: context canceled
17:36:20: Recursive Job (Level 0) cancelled: context canceled
17:36:20: Job 1 cancelled: context canceled
17:36:22: Job 2 cancelled: context deadline exceeded
17:36:22: All jobs done.

## 解析
此例子程式展示了如何使用 Go 的 context 套件來管理多個 goroutine 的生命週期。程式中建立了兩種不同的 Context：
	- context.WithCancel（為便於識別，稱之為 Context-C）
	- context.WithTimeout（為便於識別，稱之為 Context-T）
其中 Context-C 啟動了一個 inf_job goroutine（Job 1）和一個遞迴啟動共計 4 層 goroutine 的 rec_job goroutine（Level 0 至 -3）；而 Context-T 則啟動了另一個 inf_job goroutine（Job 2）。

在程式執行的最初，上述的 goroutine 隨即全數啟動並開始執行。3 秒鐘後，主程式呼叫了 Context-C 的取消函式，導致所有使用該 Context 的goroutine 接獲取消訊號並結束執行。這包括 Job 1 以及 Level 0 至 -3 的 Recursive Job。這些 goroutine 在接獲取消訊號後，印出取消的原因（context canceled）並結束。又過了 2 秒後，Context-T 達到其設定的 5 秒逾時，導致 Job 2 接獲取消訊號並結束執行，印出取消的原因（context deadline exceeded）並結束。最終，所有的 goroutine 均結束執行，主程式印出 "All jobs done." 的訊息並執行終止。

值得注意的是，Context-C 的取消動作會遞迴影響其所有衍生的子 Context，這就是為什麼 Level 0 至 -3 的 Recursive Job 都能接獲取消訊號的原因。即使將函式 rec_job 中的 defer rec_cancel() 一行刪除，這些 goroutine 仍然會因為父 Context 被取消而接獲取消訊號並結束執行。儘管若這麼做會導致 IDE 發出「lostcancel」的警告，但在這個範例中實際上並不會導致資源洩漏，因為子 Context 會隨著父 Context 的取消而自動被取消。

但無論如何，養成在不再需要 Context 時呼叫取消函式的習慣，例如在取得 Context 後立即透由 defer 陳述式宣告在函式結束時呼叫取消函式，仍然是個良好的實踐，以確保系統資源能夠被適當釋放。即使取消函式被重複呼叫，也不會造成負面效應。
*/
