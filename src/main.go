package main

/*
此目錄下的每一個 .go 檔案，皆為一項特定主題的說明，並包括程式碼與執行結果的示例，以及解析。

因為 Go 在源碼檔案架構的設計上，每個資料夾即代表一個 package，且只能有 1 個入口主函式 main，故特別建立此 main.go 檔案作為主程式入口，並透過呼叫函式的方式來執行特定主題的程式碼。

在此 main.go 檔案中，僅包含一個 main 函式，與各個主題的函式呼叫，透過註解的操作，控制要執行的主題。

執行 go run *.go，將此目錄下的所有 .go 檔案一併編譯並執行，達到測試與示範的目的。

*/

func main() {
	// 呼叫各個主題的函式
	// goroutine()           // 使用 goroutine 進行併行處理 (goroutine.go)
	// goroutine_channel()   // 使用 channel 在 goroutine 間進行通訊 (goroutine-channel.go)
	// goroutine_select()    // 使用 select statements (goroutine-select.go)
	// goroutine_waitgroup() // 使用 sync.WaitGroup 管理多個 goroutine (goroutine-waitgroup.go)
	// goroutine_context()   // 使用 context 進行 goroutine 生命週期管理 (goroutine-context.go)

	// slog_pkg()           // 使用 slog 套件進行結構化日誌記錄 (slog.go)
	// slog_workflow()      // slog 套件的主要運作方式解析 (slog2.go)
	// slog_levelvar()      // 動態切換 slog 全域紀錄層級 (slog-levelvar.go)
	// slog_replace_attr()  // 自訂 slog.HandlerOptions 的 ReplaceAttr 函式欄位以更改日誌屬性 (slog-replace_attr.go)
	slog_custom_logger() // 拓展 slog.Logger，完善自訂紀錄層級的方法 (slog-custom_logger.go)
}
