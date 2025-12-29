/*
## 使用 slog 套件進行結構化日誌記錄
Go 的標準函式庫自 Go 1.21 起引入了 log/slog 套件，支援多種日誌層級、結構化日誌訊息以及自訂輸出格式，適合用於現代應用程式的日誌需求。
- 日誌層級：預設包括 Debug、Info、Warn、Error 等 4 種層級，可根據需求進行擴展。
- 結構化日誌：支援以鍵值對（key=value）的形式記錄日誌訊息，方便後續的搜尋和分析。
- 自訂輸出格式：可自訂日誌的輸出格式，例如 JSON、純文字等，滿足不同的應用場景。

slog 套件的最基本使用方式，為 Debug、Info、Warn、Error 等函式，各自接受 1 個字串參數（顯示訊息），以及可變參數列表（結構化日誌的鍵值對），
	func Debug(msg string, args ...any)
	func Info(msg string, args ...any)
	func Warn(msg string, args ...any)
	func Error(msg string, args ...any)

在傳入可變參數列表時，必須確保參數以 鍵, 值, 鍵, 值…… 的順序成對傳入，否則會導致日誌輸出異常（例如被忽略）。雖然 slog 套件能夠容錯處理，不致使程式崩潰，但仍應在撰寫程式碼時確保鍵值對的完整性。為此目的，可利用 slog.Attr 所提供的函式建立型別安全的鍵值對。

## 利用 alog.attr 建立型別安全的鍵值對
slog.Attr 是資料結構型別，代表一組鍵值對
	type Attr struct {
	    Key string
	    Value Value			// slog.Value 型別
	}

其中 slog.Value 是 slog 套件定義的另一個資料結構型別，用於統一表示各種不同型別的日誌值。其提供了多種函式以保證日誌紀錄正確序列化，支援多種基本型別（字串、整數、浮點數、布林值等）與複雜型別（時間、日誌記錄、群組等），並且可透由延遲評估（lazy evaluation）提高效能。

實際應用上，可透由 Attr 所提供的函式來建立鍵值對，並將這些 Attr 傳入日誌函式中。從而避免型別轉換錯誤、鍵值對不完整等問題，並提高程式碼的可讀性與維護性。
	func String(key, value string) Attr
	func Int(key string, value int) Attr
	func Bool(key string, value bool) Attr
	// 還有其他型別的輔助函式...

## slog 的預設行為
slog 在預設情況下：
- 使用 os.Stderr 作為輸出目標。
- 使用文本格式的 TextHandler 來輸出日誌訊息。
- 日誌層級為 Info，這表示 Debug 級別的日誌訊息不會被輸出。

如果需要將日誌輸出到其他位置（例如檔案、遠端伺服器）、使用其他格式（例如 JSON）或調整日誌層級，可以透過自訂 Handler 來實現。
*/

package main

import (
	"fmt"
	"log/slog"
)

func slog_pkg() {
	fmt.Println("= log/slog 套件的基本使用範例")

	slog.Debug("偵錯訊息", "file", "slog.go")
	slog.Info("應用程式已啟動")
	slog.Warn("警告訊息", "key", "value")
	slog.Error("發生錯誤", "error", "Not Found", "Code", 404)

	fmt.Println("\n= 使用 slog.Attr 提供的函式正確封裝鍵值對")
	slog.Error("發生錯誤",
		slog.String("error", "Forbidden"),
		slog.Int("Code", 403),
	)
}

/*
## 執行結果範例
= log/slog 套件的基本使用範例
2025/12/27 17:32:56 INFO 應用程式已啟動
2025/12/27 17:32:56 WARN 警告訊息 key=value
2025/12/27 17:32:56 ERROR 發生錯誤 error="Not Found" Code=404

= 使用 slog.Attr 提供的函式正確封裝鍵值對
2025/12/27 17:32:56 ERROR 發生錯誤 error=Forbidden Code=403

## 解析
由於 slog 在預設情況下只會輸出 Info 以上級別的日誌，因此 Debug 級別的訊息在此並未顯示出來。此外，直接傳入鍵值對時，若未成對提供鍵與值，則會導致該鍵值對被忽略，進而影響日誌的完整性。透過 slog.Attr 提供的函式建立鍵值對，可以確保日誌輸出的正確性與一致性。

由於作業系統通常會將 STDOUT 與 STDERR 都導向終端機輸出，可以將程式碼編譯為可執行檔後，啟動執行並將 STDOUT 與 STDERR 重新導向，以觀察日誌輸出的差異。例如（假設執行檔名稱為 slog_example）
	./slog_example 1> /dev/null	# 將 STDOUT 導向 /dev/null 丟棄，僅保留 STDERR 輸出
*/
