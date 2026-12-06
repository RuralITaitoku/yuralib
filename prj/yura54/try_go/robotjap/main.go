package main

import (
	"time"
	"github.com/go-vgo/robotgo"
)

func main() {
	// 画面サイズを取得
	w, h := robotgo.GetScreenSize()
	_ = w
	_ = h

	// マウスを (500, 500) に移動して左クリック
	robotgo.Move(500, 500)
	robotgo.Click()

	// 少し待ってから文字列を入力
	time.Sleep(500 * time.Millisecond)
	robotgo.TypeStr("Hello, robotgo!")
	robotgo.KeyTap("enter")
}

