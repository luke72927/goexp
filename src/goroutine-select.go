/*
## select statements
select 是專門用來處理多個通道操作的控制結構，作用類似於 switch。主要特性包括：
- 同時監聽多個通道：select 等待其中任一通道可用，進行接收或者發送的操作。
- 隨機選擇：如果有多個通道同時可用，select 會隨機選擇其中一個執行。
- 阻塞行為：如果所有通道都不可用，select 會阻塞，直到有通道可用。
- 預設行為：如果加上 default 子句，當所有通道都不可用時，則會執行 default，以避免阻塞。

select 另可另可用於實現逾時（timeout）控制，例如使用 time.After 通道來設定操作的最大等待時間。
	case <-time.After(2 * time.Second):

注意使用 time.After 通道進行逾時控制時，不宜與 default 子句同時使用。由於 default 子句的功能是避免阻塞，將導致逾時控制的分支永遠不會被執行，從而失去逾時控制的效果。
*/

package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func goroutine_select() {
	// 建立 2 個型別為 bool 的通道
	c1 := make(chan bool)
	c2 := make(chan bool)

	// 啟動 boys、girls 等 2 個 goroutine，並分別傳入 c1、c2 通道
	go boys(c1)
	go girls(c2)

	// 使用 select 等待其中一個通道傳來訊號
	// 但若等待超過 2.5 秒（2,500 ms），則進行逾時處理
	select {
	case <-c1:
		fmt.Println("Got boys.")
	case <-c2:
		fmt.Println("Got girls.")
	case <-time.After(2500 * time.Millisecond):
		fmt.Println("Got nobody.")
	}
}

func boys(c1 chan<- bool) {
	// 隨機等待 1 到 5 秒
	t := rand.IntN(5) + 1
	fmt.Printf("Boys: %d seconds\n", t)
	time.Sleep(time.Duration(t) * time.Second)
	// 傳送訊號到通道
	c1 <- true
}

func girls(c2 chan<- bool) {
	// 隨機等待 1 到 5 秒
	t := rand.IntN(5) + 1
	fmt.Printf("Girls: %d seconds\n", t)
	time.Sleep(time.Duration(t) * time.Second)
	// 傳送訊號到通道
	c2 <- true
}

/*
## 執行結果範例
Girls: 1 seconds
Boys: 2 seconds
Got girls.

## 解析
通道 c1 與 c2 由於在 goroutine boys 與 girls 皆加入了隨機的延遲，因此 select 會阻塞等待數秒，直到其中一個通道先傳來資料為止。但倘若兩個通道的延遲均在 3 秒或以上，則會因為阻塞超過 2.5 秒而觸發逾時處理。
*/
