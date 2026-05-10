package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
)

func startPprof() {
	go func() {
		fmt.Println("pprof listening on :6060")
		http.ListenAndServe(":6060", nil)
	}()
}