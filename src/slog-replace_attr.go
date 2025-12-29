/*
## 自訂 slog.HandlerOptions 的 ReplaceAttr 函式欄位以更改日誌屬性
在 HandlerOptions 資料結構中，包括一個 ReplaceAttr 欄位，其型別為函式，用於自訂日誌屬性的函式，允許攔截並修改、刪除或替換日誌的屬性（slog.Attr）。
	type HandlerOptions struct {
		// 省略其他欄位……
		ReplaceAttr func(groups []string, a Attr) Attr
	}

ReplaceAttr 欄位函式接受兩個參數：
- groups：字串切片，表示當前日誌屬性所在的群組路徑（由外層至內層）。若當前日誌屬性不存在於任何群組中，則該切片為空。
- a：slog.Attr 型別的值，表示當前正在處理的日誌屬性。

傳回值為 slog.Attr 型別，表示經過修改後的日誌屬性。若希望保留屬性，可將輸入的參數 a 逕行回傳；若希望刪除該屬性，則可傳回 slog.Attr{}（空的 Attr）。

常見應用場景例如：
- 自訂時間格式：改為本地化或特定格式
- 隱藏敏感資訊：密碼、token、信用卡號等
- 改寫欄位名稱：縮短預設鍵名以減少日誌大小或避免名稱衝突
- 增加前綴或後綴：為特定屬性加上標記
- 條件式屬性：根據條件決定是否顯示某些屬性
- 自訂層級顯示：修改層級名稱或格式
- 移除不必要的屬性：減少日誌輸出量

以下以修改日誌屬性的層級名稱（level）為例，在此之前，請先參考 slog.Attr 資料結構型別，以及 slog 的幾個重要常數
	type Attr struct {
		Key   string
		Value Value				// slog.Value 型別
	}

	const (
		TimeKey = "time"		// 日誌時間戳記的預設鍵名
		LevelKey = "level"		// 日誌層級名稱的預設鍵名
		MessageKey = "msg"		// 日誌訊息的預設鍵名
		SourceKey = "source"	// 日誌來源的預設鍵名
	)

例如自訂層級
	const LevelCaution Level = 2
將其顯示的名稱從預設的 INFO+2 更改為 CAUTION。

這可以透過在 ReplaceAttr 函式中檢查屬性參數 a 的 Key 是否為 "level"，並根據需要修改其值來實現。
	func(groups []string, a slog.Attr) slog.Attr {
		// 檢查鍵名是否為「層級」欄位
	    if a.Key == slog.LevelKey {
			// 確認屬性值 a.Value 是 slog.Level 型別，且其值等於自訂的 LevelCaution 層級
			// 為避免誤把其他屬性值當成「層級」來處理而導致輸出錯誤，尤其 slog.Value 型別可表示多種不同型別的值，必須進行型別斷言
			// slog.Value.Any() 方法取得 slog.Value 所封裝的原始值
			// value, ok := x.(T) 用於進行型別斷言，若成功則 ok 為 true，value 為斷言後的值；否則 ok 為 false，value 為該型別（T）的零值
	        if level, ok := a.Value.Any().(slog.Level); ok && level == LevelCaution {
	            // 修改屬性的值為自訂的層級名稱，使用 slog.StringValue 函式建立新的 slog.Value 並確保型別安全
	            return slog.Attr{
	                Key:   a.Key,
	                Value: slog.StringValue("CAUTION"),
	            }
	        }
	    }
	}
*/

package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"
)

func slog_replace_attr() {
	// 宣告一個自訂的紀錄層級的常數 LevelCaution，型別為 slog.Level，設定嚴重在 Info 與 Warn 之間
	const LevelCaution slog.Level = 2

	// slog 預設紀錄格式 ===============
	fmt.Println("= slog 預設紀錄行為")
	h_default := slog.NewTextHandler(os.Stdout, nil)
	logger_default := slog.New(h_default)

	logger_default.Info("使用者登入", slog.String("user", "alice"), slog.String("passwd", "bob5466"))
	logger_default.LogAttrs(context.Background(), LevelCaution, "自訂警示", slog.String("user", "Mike"))
	logger_default.Error("發生錯誤", "error", "Not Found", "Code", 404)

	// 自訂 ReplaceAttr 函式以更改層級名稱 ===============
	fmt.Println("\n= 自訂層級名稱")
	h_modLv := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// 檢查鍵名是否為「層級」欄位
			if a.Key == slog.LevelKey {
				// 確認屬性值 a.Value 是 slog.Level 型別
				// 為避免誤把其他屬性值當成「層級」來處理而導致輸出錯誤，尤其 slog.Value 型別可表示多種不同型別的值，必須進行型別斷言
				// slog.Value.Any() 方法取得 slog.Value 所封裝的原始值
				// value, ok := x.(T) 用於進行型別斷言，若成功則 ok 為 true，value 為斷言後的值；否則 ok 為 false，value 為該型別（T）的零值
				if level, ok := a.Value.Any().(slog.Level); ok {
					// 修改屬性的值為自訂的層級名稱，使用 slog.StringValue 函式建立新的 slog.Value 並確保型別安全
					// 分別將 DEBUG、INFO、WARN、ERROR 層級名稱更改為較短的縮寫 DBG、INF、WRN、ERR，並將自訂的 LevelCaution 層級名稱設為 CAU
					switch level {
					case slog.LevelDebug:
						a.Value = slog.StringValue("DBG")
					case slog.LevelInfo:
						a.Value = slog.StringValue("INF")
					case LevelCaution:
						a.Value = slog.StringValue("CAU")
					case slog.LevelWarn:
						a.Value = slog.StringValue("WRN")
					case slog.LevelError:
						a.Value = slog.StringValue("ERR")
					}
				}
			}
			return a
		},
	})
	logger_modLv := slog.New(h_modLv)

	logger_modLv.Info("使用者登入", slog.String("user", "alice"), slog.String("passwd", "bob5466"))
	logger_modLv.LogAttrs(context.Background(), LevelCaution, "自訂警示", slog.String("user", "Mike"))
	logger_modLv.Error("發生錯誤", "error", "Not Found", "Code", 404)

	// 自訂 ReplaceAttr 函式以更改時間格式 ===============
	fmt.Println("\n= 自訂時間格式")
	h_modTime := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// 檢查鍵名是否為「時間」欄位
			if a.Key == slog.TimeKey {
				t := a.Value.Time()                 // 將屬性值 a.Value 以 Time 方法轉換為 time.Time 型別
				tFormat := t.Format(time.RFC822)    // 將時間格式化為自訂的字串格式："02 Jan 06 15:04 MST"
				a.Value = slog.StringValue(tFormat) // time.Format 方法輸出的是字串型別
			}
			return a
		},
	})
	logger_modTime := slog.New(h_modTime)

	logger_modTime.Info("使用者登入", slog.String("user", "alice"), slog.String("passwd", "bob5466"))
	logger_modTime.LogAttrs(context.Background(), LevelCaution, "自訂警示", slog.String("user", "Mike"))
	logger_modTime.Error("發生錯誤", "error", "Not Found", "Code", 404)

	// 自訂 ReplaceAttr 函式以隱藏敏感資訊 ===============
	fmt.Println("\n= 隱藏敏感資訊")
	h_modHide := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// 檢查鍵名是否為「passwd」欄位
			if a.Key == "passwd" {
				// 將敏感資訊以星號遮蔽
				a.Value = slog.StringValue("****")
			}
			return a
		},
	})
	logger_modHide := slog.New(h_modHide)

	logger_modHide.Info("使用者登入", slog.String("user", "alice"), slog.String("passwd", "bob5466"))
	logger_modHide.LogAttrs(context.Background(), LevelCaution, "自訂警示", slog.String("user", "Mike"))
	logger_modHide.Error("發生錯誤", "error", "Not Found", "Code", 404)

	// 自訂 ReplaceAttr 函式以移除時間戳記資訊 ===============
	fmt.Println("\n= 移除時間戳記資訊")
	h_modRmT := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// 檢查鍵名是否為「時間」欄位
			if a.Key == slog.TimeKey {
				// 回傳空的 slog.Attr 結構以移除該屬性
				return slog.Attr{}
			}
			return a
		},
	})
	logger_modRmT := slog.New(h_modRmT)

	logger_modRmT.Info("使用者登入", slog.String("user", "alice"), slog.String("passwd", "bob5466"))
	logger_modRmT.LogAttrs(context.Background(), LevelCaution, "自訂警示", slog.String("user", "Mike"))
	logger_modRmT.Error("發生錯誤", "error", "Not Found", "Code", 404)
}

/*
## 執行結果範例
= slog 預設紀錄行為
time=2025-12-28T13:58:28.626Z level=INFO msg=使用者登入 user=alice passwd=bob5466
time=2025-12-28T13:58:28.626Z level=INFO+2 msg=自訂警示 user=Mike
time=2025-12-28T13:58:28.626Z level=ERROR msg=發生錯誤 error="Not Found" Code=404

= 自訂層級名稱
time=2025-12-28T13:58:28.626Z level=INF msg=使用者登入 user=alice passwd=bob5466
time=2025-12-28T13:58:28.626Z level=CAU msg=自訂警示 user=Mike
time=2025-12-28T13:58:28.626Z level=ERR msg=發生錯誤 error="Not Found" Code=404

= 自訂時間格式
time="28 Dec 25 13:58 UTC" level=INFO msg=使用者登入 user=alice passwd=bob5466
time="28 Dec 25 13:58 UTC" level=INFO+2 msg=自訂警示 user=Mike
time="28 Dec 25 13:58 UTC" level=ERROR msg=發生錯誤 error="Not Found" Code=404

= 隱藏敏感資訊
time=2025-12-28T13:58:28.626Z level=INFO msg=使用者登入 user=alice passwd=****
time=2025-12-28T13:58:28.626Z level=INFO+2 msg=自訂警示 user=Mike
time=2025-12-28T13:58:28.626Z level=ERROR msg=發生錯誤 error="Not Found" Code=404

= 移除時間戳記資訊
level=INFO msg=使用者登入 user=alice passwd=bob5466
level=INFO+2 msg=自訂警示 user=Mike
level=ERROR msg=發生錯誤 error="Not Found" Code=404

## 解析
透過自訂 slog.HandlerOptions 的 ReplaceAttr 函式欄位，可以靈活地修改日誌屬性，以滿足不同的需求。無論是更改層級名稱、調整時間格式、隱藏敏感資訊，還是移除不必要的屬性，都能夠輕鬆實現，從而提升日誌的可讀性與安全性。惟必須注意，ReplaceAttr 函式會在每次日誌輸出時被調用，影響日誌記錄的整體效能，應避免在函式中執行過於複雜或耗時的操作。
*/
