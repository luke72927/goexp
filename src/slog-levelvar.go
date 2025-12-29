/*
## 動態切換 slog 全域紀錄層級
slog 套件支援動態切換紀錄層級的功能，透過 slog.LevelVar 資料結構型別所提供的方法來實現，在程式執行期間動態調整日誌層級，而不需要重新建立 Logger 或 Handler。

slog.LevelVar 提供了 Set 方法來設定新的日誌層級，並且會立即生效，影響後續的日誌輸出；此外，其支援多個 goroutine 同時存取，確保在併發環境下的安全性。

slog.LevelVar 的基本用法
- 宣告一個 slog.LevelVar 型別的變數，並透由 Set 方法設定初始的日誌層級。
	func (v *LevelVar) Set(l Level)
- 在建立 Handler 時，將該 LevelVar 傳入 HandlerOptions 的 Level 屬性中。
- 需要時，呼叫 Set 方法來動態調整日誌層級。

此外，slog.LevelVar 也提供了 Level 方法來取得目前的日誌層級；String 方法則可取得目前層級的字串表示形式。
	func (v *LevelVar) Level() Level
	func (v *LevelVar) String() string

動態切換紀錄層級的應用情境，例如
- 開發或測試環境：將日誌層級設定為 Debug，以便獲取詳細的診斷資訊，俟正式環境時再調整為較高的層級。
- 啟動參數或環境變數控制：根據啟動應用程式時所設定的參數或環境變數，動態調整日誌輸出層級。
- HTTP 端點控制：針對附帶特定的查詢字串的 HTTP 請求調整日誌輸出，以便追蹤問題。
- 根據系統負載或運行狀態動態調整：在高負載時調升日誌層級以減少 I/O 負擔。

注意：LevelVar 適用於全域層級切換（如運維操作、系統負載調整），其在併發環境下的安全性，意指多個 goroutine 可同時讀取與修改 LevelVar 的值而不會導致資料競爭。然而，LevelVar 並不適用於針對併行的多個請求或 goroutine 進行不同細粒度的日誌層級控制。此等情境下，宜自訂或預建不同紀錄層級的 Logger 與 Handler，並視需要擇選啟用，以確保日誌輸出的正確性與一致性。
*/

package main

import (
	"fmt"
	"log/slog"
	"os"
)

func slog_levelvar() {
	// 宣告 slog.LevelVar 型別變數，並設定初始紀錄層級
	levelVar := new(slog.LevelVar)
	levelVar.Set(slog.LevelInfo) // 初始層級為 Info

	// 在 HandlerOptions 中使用 LevelVar，建立 Handler 與 Logger
	opts := &slog.HandlerOptions{
		Level: levelVar, // 使用動態層級
	}
	handler := slog.NewTextHandler(os.Stdout, opts)
	logger := slog.New(handler)

	// 使用 logger
	fmt.Printf("= 目前的 LOG 層級為 %v\n", levelVar.String())
	logger.Debug("這不會顯示") // Debug < Info
	logger.Info("這會顯示")   // Info = Info ✓

	// 動態調整層級
	levelVar.Set(slog.LevelDebug) // 將層級調降為 Debug

	fmt.Printf("= LOG 層級自此刻起切換為 %v\n", levelVar.String())
	logger.Debug("現在 Debug 也會顯示了") // Debug = Debug ✓
	logger.Info("Info 依然顯示")
}

/*
## 執行結果範例
= 目前的 LOG 層級為 LevelVar(INFO)
time=2025-12-28T10:06:23.899Z level=INFO msg=這會顯示
= LOG 層級自此刻起切換為 LevelVar(DEBUG)
time=2025-12-28T10:06:23.900Z level=DEBUG msg="現在 Debug 也會顯示了"
time=2025-12-28T10:06:23.900Z level=INFO msg="Info 依然顯示"
*/
