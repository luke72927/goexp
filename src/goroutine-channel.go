/*
## 通道（channel）的宣告
	var ch chan int		// 配合 chan 關鍵字宣告一個通道變數 ch，型態為 int，但尚未初始化，不能直接使用。
	ch = make(chan int)	// 使用內建函式 make 初始化通道 ch，現在 ch 可以用來傳送和接收 int 型態的值。

	ch := make(chan int)		// 宣告同時初始化一個無緩衝通道 ch，型態為 int；
   								// 無緩衝意即傳送與接收都會阻塞，直到另一方準備好。
	ch := make(chan int, 10)	// 宣告同時初始化一個有緩衝通道 ch，型態為 int，緩衝區大小為 10；
   								// 傳送方可以在緩衝區滿之前繼續傳送，接收方可以在緩衝區有資料時接收。

通道遵循先進先出（FIFO）的原則，資料會依照送入的順序被取出。

緩衝容量一經指定即無法改變。若嘗試將資料傳入緩衝已滿的通道，或自無資料的通道執行接收時，會發生阻塞（blocking），程式碼將停在該行，直到阻塞排除才繼續執行後續的程式碼。

若所有的 goroutine 都發生阻塞，或通道操作未匹配（傳送而沒有對應的接收方，或接收沒有對應的傳送方），將造成死鎖（deadlock），導致程式崩潰並產生 panic。

## 在函式中使用通道
	func fun(i chan int)	// 宣告函式 fun，其接受一個通道參數 i，型態為 int。

	func fun(i chan<- int)	// 宣告函式 fun，其接受一個只能傳送（送入通道）資料的通道參數 i，型態為 int。
	func fun(i <-chan int)	// 宣告函式 fun，其接受一個只能接收（從通道取出）資料的通道參數 i，型態為 int。

## 關閉通道
	close(ch)	// 使用內建函式 close 關閉通道 ch，表示不再有資料會被傳送到該通道。

關閉通道的操作通常由傳送方執行，以通知接收方不會再有更多資料傳送過來。關閉通道後，仍可自通道接收資料，直到通道中的資料被取完為止（其後的接收操作不會發生阻塞，而是傳回該型別的零值）。若向已關閉的通道傳送資料，或重複關閉已關閉的通道時，會引發 panic。

在接收通道資料時，可以使用逗號 ok（comma ok）語法來判斷通道是否已被關閉。
	value, ok := <-ch

如果 ok 為 true，表示通道尚未關閉，或通道雖已關閉但尚有資料可取；如果 ok 為 false，表示通道已關閉且已無資料可取。

或使用 for range 迴圈來接收通道資料，直到當通道關閉且資料取完後自動結束。
	for v := range ch {
		// 處理接收到的資料 v
	}

## 通道的容量與使用量
	cap(ch)	// 使用內建函式 cap 取得通道 ch 的容量（緩衝區大小）。
	len(ch)	// 使用內建函式 len 取得通道 ch 中目前的資料數量。

若 ch 是無緩衝通道，cap(ch) 會回傳 0，而 len(ch) 永遠也是 0。
*/

package main

import (
	"fmt"
	"time"
)

func goroutine_channel() {
	// 宣告並初始化一個有緩衝通道 x，型態為 int，緩衝區大小為 3
	x := make(chan int, 3)

	// 啟動一個 goroutine 執行 receiver 函式，傳入通道 x
	go receiver(x)

	// 將 0 ~ 9 以每隔 1 秒的速度傳送到通道 x 中
	for i := 0; i < 10; i++ {
		x <- i
		fmt.Printf("%v: Main send '%d' into channel x, usage: %d/%d\n", time.Now().Format(time.StampMicro), i, len(x), cap(x))
		time.Sleep(time.Second)
	}

	// 傳送完成後關閉通道 x
	close(x)

	fmt.Printf("%v: Main Done.\n", time.Now().Format(time.StampMicro))

	// 等待一段時間以確保 receiver goroutine 有足夠時間處理完所有資料
	time.Sleep(20 * time.Second)
}

func receiver(x <-chan int) {
	fmt.Printf("%v: == Receiver ON.\n", time.Now().Format(time.StampMicro))

	// 以每隔 3 秒的速度，自通道 x 接收資料，直到通道關閉且資料取完
	for v := range x {
		fmt.Printf("%v: == Receiver got '%d' form channel x, usage: %d/%d\n", time.Now().Format(time.StampMicro), v, len(x), cap(x))
		time.Sleep(3 * time.Second)
	}
	fmt.Printf("%v: == Receiver Done.\n", time.Now().Format(time.StampMicro))
}

/*
## 執行結果範例
Dec 25 07:27:04.204703: Main send '0' into channel x, usage: 1/3
Dec 25 07:27:04.204727: == Receiver ON.
Dec 25 07:27:04.204767: == Receiver got '0' form channel x, usage: 0/3
Dec 25 07:27:05.204868: Main send '1' into channel x, usage: 1/3
Dec 25 07:27:06.204987: Main send '2' into channel x, usage: 2/3
Dec 25 07:27:07.205333: Main send '3' into channel x, usage: 3/3
Dec 25 07:27:07.205363: == Receiver got '1' form channel x, usage: 2/3
Dec 25 07:27:08.206222: Main send '4' into channel x, usage: 3/3
Dec 25 07:27:10.206226: == Receiver got '2' form channel x, usage: 3/3
Dec 25 07:27:10.206280: Main send '5' into channel x, usage: 3/3
Dec 25 07:27:13.207229: == Receiver got '3' form channel x, usage: 3/3
Dec 25 07:27:13.207248: Main send '6' into channel x, usage: 3/3
Dec 25 07:27:16.208230: == Receiver got '4' form channel x, usage: 3/3
Dec 25 07:27:16.208246: Main send '7' into channel x, usage: 3/3
Dec 25 07:27:19.209227: == Receiver got '5' form channel x, usage: 3/3
Dec 25 07:27:19.209242: Main send '8' into channel x, usage: 3/3
Dec 25 07:27:22.210275: == Receiver got '6' form channel x, usage: 3/3
Dec 25 07:27:22.210291: Main send '9' into channel x, usage: 3/3
Dec 25 07:27:23.211335: Main Done.
Dec 25 07:27:25.211496: == Receiver got '7' form channel x, usage: 2/3
Dec 25 07:27:28.213275: == Receiver got '8' form channel x, usage: 1/3
Dec 25 07:27:31.215359: == Receiver got '9' form channel x, usage: 0/3
Dec 25 07:27:34.217287: == Receiver Done.

## 解析
在 Main 欲傳送 '5' 的時候，通道緩衝已滿導致發生阻塞，直到 Receiver 接收到 '2' 後才解除阻塞遂行傳送，後續一直到 '9' 皆是如此。
*/
