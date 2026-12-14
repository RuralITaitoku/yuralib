package main

import (
	"os"
	"log"
	"jap54/jap"
)

func run(args []string) {
	s := jap.New[string]()
    argc := len(args)
    for i := 0; i < argc; i++ {
        arg := args[i]
        log.Println("debug", arg)
		if arg == "print" {
			p, _ := s.Pop()
			log.Println("------", p)
		} else {
			s.Push(arg)
		}
    }
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	run(os.Args)
}


