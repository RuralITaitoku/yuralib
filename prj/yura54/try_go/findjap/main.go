package main

import (
	"log"
	"os"
)
func main() {
	log.Println("test")
    // 引数の処理
    argc := len(os.Args)
    for i := 0; i < argc; i++ {
        arg := os.Args[i]
        log.Println("debug", arg)
    }
 }
