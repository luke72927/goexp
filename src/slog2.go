/*
## slog 套件的主要運作方式解析
slog 採用模組化的架構，將日誌處理分解為不同的組件協同工作。 主要組件包括：
- Logger：日誌記錄器，負責接收日誌訊息並將其傳遞給對應的 Handler 進行處理。
- Handler：日誌處理器，負責將日誌訊息格式化並輸出到指定的目標（例如檔案、終端機、遠端伺服器等）。
- Level：日誌層級，定義了不同嚴重程度的日誌訊息（例如 Debug、Info、Warn、Error 等）。使用者可以在呼叫 Logger 的方法時設定日誌層級，以供 Handler 篩選哪些層級的日誌紀錄最終會被輸出。
- Attr 和 Value：用於表示結構化日誌的鍵值對，支援多種資料型別，並提供型別安全的建立方式。

## slog.Logger
Logger 是一個資料結構型別，作為日誌記錄器的功能，提供了多種方法，分別對應不同層級的日誌訊息。主要包括
	func (l *Logger) Debug(msg string, args ...any)
	func (l *Logger) Info(msg string, args ...any)
	func (l *Logger) Warn(msg string, args ...any)
	func (l *Logger) Error(msg string, args ...any)

這些方法會建立一個 slog.Record，由 slog 套件定義的另一個資料結構型別，包含日誌訊息、層級、時間戳記等資訊，然後將該 Record 傳遞給 Logger 所關聯的 Handler 進行處理。

## slog.Handler
Handler 是一個介面型別，定義了日誌處理器的行為。slog 套件提供了多種內建的 Handler，例如 TextHandler、JSONHandler 等，分別用於將日誌訊息格式化為純文字或 JSON 格式並輸出。

對於 slog 內建提供的 TextHandler、JSONHandler 等 Handler，另可透過 HandlerOptions 資料結構來進行自訂設定，主要包括：
	type HandlerOptions struct {
	    Level     Leveler	// 設定過濾條件，只有高於或等於該層級的日誌訊息才會被輸出。
	    AddSource bool		// 是否在日誌訊息中增加 1 個鍵名為 source 的欄位（此乃由常數 slog.SourceKey 所定義），紀錄源碼位置（檔案名稱與行號）。
		ReplaceAttr func(groups []string, a Attr) Attr	// 用於自訂日誌屬性的函式，允許攔截並修改、刪除或替換日誌的屬性（slog.Attr）
	}

有關 ReplaceAttr 的應用，詳後續說明。

若將 HandlerOptions 之值設定為 nil，則會使用預設值（紀錄層級為 Info，且不加入源碼位置）。

## 實務運用
在程式設計中實務運用 slog 套件時，通常會先建立一個 Handler。通常使用內建的 NewTextHandler 函式或 NewJSONHandler 函式為之
	func NewTextHandler(w io.Writer, opts *HandlerOptions) *TextHandler
	func NewJSONHandler(w io.Writer, opts *HandlerOptions) *JSONHandler

呼叫這些函式時，需傳入兩個參數：
- w：io.Writer 介面型別的值，指定日誌輸出的目標位置（例如 os.Stdout、os.Stderr、檔案、網路位置等）。
- opts：*HandlerOptions 型別的指標，指定 Handler 的自訂設定選項；若不需要自訂設定，可傳入 nil 使用預設值。

然後利用該 Handler 建立一個 Logger，可使用 slog.New 函式
	func New(handler Handler) *Logger

接著，透過 Logger 的方法來記錄日誌訊息。

## 自訂紀錄層級
slog 預設有 4 個紀錄層級，以 slog.Level 型別表示
	type Level int
	const (
		LevelDebug Level = -4
		LevelInfo  Level = 0
		LevelWarn  Level = 4
		LevelError Level = 8
	)

使用者可根據需求自訂更多的紀錄層級，最簡單的方式，是直接宣告新的 slog.Level 常數。例如，新增一個 LevelCaution 層級，整數值設為 2，使其落在 Info 與 Warn 之間
	const LevelCaution Level = 2

然後，呼叫 Logger 所提供的 Log 方法或 LogAttrs 方法，並傳入自訂的層級
	func (l *Logger) Log(ctx context.Context, level Level, msg string, args ...any)
	func (l *Logger) LogAttrs(ctx context.Context, level Level, msg string, attrs ...Attr)

在上述兩個方法中，皆需傳入 context.Context 型別的參數，主要是為了擴展性和與其他系統（如追蹤、監控）整合而設計，例如在分散式系統中傳遞追蹤資訊、寫入至遠端伺服器時的逾時處置。若無特定需求，
可傳入 context.Background() 作為其值。以 slog 內建的 TextHandler 和 JSONHandler 而言，並不會使用該 Context，需要自訂 Handler 才能利用。
*/

package main

import (
	"context"
	"log/slog"
	"os"
)

func slog_workflow() {
	// (optional) 若有需要自訂紀錄層級時
	// 宣告一個自訂的紀錄層級的常數 LevelCaution，型別為 slog.Level，設定嚴重在 Info 與 Warn 之間
	const LevelCaution slog.Level = 2

	// 建立 Handler
	// 例如使用 slog 內建的 TextHandler，輸出目標為 os.Stdout，使用預設的 HandlerOptions
	// handler := slog.NewTextHandler(os.Stdout, nil)
	handler := slog.NewJSONHandler(os.Stdout, nil)

	// 建立 Logger，並關聯剛建立的 Handler
	logger := slog.New(handler)

	logger.Debug("這是一條偵錯訊息", "file", "slog.go") // 不會被輸出，因為層級低於 Info
	logger.Info("應用程式已啟動")
	logger.LogAttrs(context.Background(), LevelCaution, "這是一條自訂的警示訊息", slog.String("user", "alice"))
	logger.Error("發生錯誤", "error", "Not Found", "Code", 404)
}

/*
## 執行結果範例
time=2025-12-28T08:28:21.369Z level=INFO msg=應用程式已啟動
time=2025-12-28T08:28:21.369Z level=INFO+2 msg=這是一條自訂的警示訊息 user=alice
time=2025-12-28T08:28:21.369Z level=ERROR msg=發生錯誤 error="Not Found" Code=404

## 解析
由於預設的 HandlerOptions 將日誌層級設定為 Info，故 Debug 級別的日誌訊息不會被輸出。而自訂的 LevelCaution 層級高於 Info，因此會被輸出，惟顯示的層級名稱為 INFO+2。欲使用自訂的層級名稱（例如 CAUTION），需要自訂 Logger 並在 HandlerOptions 中設定 ReplaceAttr 函式，以攔截並修改日誌屬性中的層級名稱，這一點將在後續的主題中（slog-replace_attr.go）進行說明。
*/
