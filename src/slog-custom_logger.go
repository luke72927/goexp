/*
## 拓展 slog.Logger，完善自訂紀錄層級的方法
在之前主題中，已介紹了如何建立自訂的紀錄層級，並呼叫 Logger 所提供的 Log 方法或 LogAttrs 方法，傳入自訂的層級遂行紀錄（slog2.go）；並且介紹了如何利用 slog.HandlerOptions 的 ReplaceAttr 函式欄位，攔截並修改自訂紀錄層級的顯示名稱（slog-replace_attr.go）。

然而，slog 預設的 Debug、Info、Warn、Error 層級，皆有對應的 Logger 方法，例如 Debug、Info、Warn、Error 等方法可供呼叫。本文將說明，如何拓展 Logger 的功能，為自訂的紀錄層級建立專屬的方法，以提升使用的便利性與程式碼的可讀性。

首先，需要定義一個新的 Logger 型別，並將 slog.Logger 嵌入其中。
	type mLogger struct {
		// 資料結構通常需指定欄位名稱，此處以匿名欄位（anonymous field）方式，將 slog.Logger 資料結構型別，以指標的形式崁入（embedding）
		// 由於是匿名欄位，*slog.Logger 的所有資料欄位與方法，皆會自動提升至 mLogger 中
		// 換句話說，mLogger 自動繼承了 slog.Logger 的所有資料欄位以及方法
		// 雖然並未明確指定欄位名稱，Go 編譯器仍會自動為這個匿名欄位產生一個隱式的欄位名稱，即為型別名稱 Logger（去除指標符號 *，除非有名稱衝突的情況，否則亦去除所有的 package 前綴）
	    *slog.Logger
	}

接著製作一個建構子函式，用於建立並回傳 mLogger 的實作。在建構子函式中，需先建立 slog.Logger 的實例，然後將其嵌入至 mLogger 中。

通常在建立 Logger 時，會呼叫 slog 套件所提供的建構子函式 slog.New，傳入一個 slog.Handler 介面型別的參數以指定日誌的輸出行為，回傳 *slog.Logger（資料結構型別的指標）的實例。
	func New(h Handler) *Logger

而此例的建構子函式則會回傳 *mLogger 型別的實例，實際上是將 slog.New 建構子函式所回傳的 *slog.Logger 包裝在 mLogger 中，並回傳其指標。
	func NewmLogger(h slog.Handler) *mLogger {
	return &mLogger{
		Logger: slog.New(h),		// 建立新的 slog.Logger 並賦值給嵌入欄位，欄位名稱為 Go 編譯器自動為匿名欄位產生的隱式名稱 Logger
	}
}

最後，為 mLogger 新增一個 Caut 方法，該方法內部呼叫嵌入的 slog.Logger 的 Log 方法，並傳入自訂的層級常數（LevelCaution）與其他參數。
	func (l *mLogger) Caut(msg string, args ...any) {
		l.Log(context.Background(), LevelCaution, msg, args...)
	}

接下來，即可在主程式中建立 Handler，然後透過自訂的建構子函式建立 mLogger 的實例，並呼叫 Caut 方法來記錄自訂層級的日誌訊息。
*/

package main

import (
	"context"
	"log/slog"
	"os"
)

// 自訂 mLogger 型別，嵌入 *slog.Logger 以繼承並拓展其功能
type mLogger struct {
	*slog.Logger // 嵌入 slog.Logger 型別
}

// 建構子函式，建立並回傳 *mLogger 型別的實例
func NewmLogger(h slog.Handler) *mLogger {
	return &mLogger{
		Logger: slog.New(h), // 建立新的 slog.Logger 並賦值給嵌入欄位，欄位名稱為 Go 編譯器自動為匿名欄位產生的隱式名稱 Logger
	}
}

// 宣告一個自訂的紀錄層級的常數 LevelCaution，型別為 slog.Level，設定嚴重在 Info 與 Warn 之間
const LevelCaution slog.Level = 2

// 為 mLogger 型別拓展 Caut 方法，用於記錄自訂的 LevelCaution 層級日誌
func (l *mLogger) Caut(msg string, args ...any) {
	l.Log(context.Background(), LevelCaution, msg, args...)
}

func slog_custom_logger() {
	// 建立 Handler
	// 自訂紀錄層級通常需要搭配自訂 slog.HandlerOptions 的 ReplaceAttr 函式欄位（參見 slog-replace_attr.go），以正確顯示層級名稱，本例為簡化起見，使用預設設定
	h := slog.NewTextHandler(os.Stdout, nil)

	// 建立 mLogger 實例
	logger := NewmLogger(h)

	// 記錄日誌
	logger.Debug("這是一條偵錯訊息", "file", "slog.go")              // 不會被輸出，因為層級低於 Info
	logger.Info("應用程式已啟動")                                   // 繼承自 slog.Logger 的 Info 方法
	logger.Caut("這是一條自訂的警示訊息", slog.String("user", "alice")) // 拓展自訂的 Caut 方法
	logger.Warn("警告訊息", "key", "value")                      // 繼承自 slog.Logger 的 Warn 方法
	logger.Error("發生錯誤", "error", "Not Found", "Code", 404)  // 繼承自 slog.Logger 的 Error 方法
}

/*
## 執行結果範例
time=2025-12-28T16:26:27.709Z level=INFO msg=應用程式已啟動
time=2025-12-28T16:26:27.710Z level=INFO+2 msg=這是一條自訂的警示訊息 user=alice
time=2025-12-28T16:26:27.710Z level=WARN msg=警告訊息 key=value
time=2025-12-28T16:26:27.710Z level=ERROR msg=發生錯誤 error="Not Found" Code=404

## 解析
由於預設的 HandlerOptions 將日誌層級設定為 Info，故 Debug 級別的日誌訊息不會被輸出。而自訂的 LevelCaution 層級高於 Info，因此會被輸出，惟顯示的層級名稱為 INFO+2。欲使用自訂的層級名稱（例如 CAUTION），需要在建立 Handler 時，自訂 slog.HandlerOptions 的 ReplaceAttr 函式欄位，以攔截並修改日誌屬性中的層級名稱，這一點可參考之前探討的主題（slog-replace_attr.go）。
*/
