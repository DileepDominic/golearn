package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"time"
)

func printMemStats() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Println("========== MEMORY STATS ==========")
	fmt.Printf("Alloc                = %v MB\n", bToMb(m.Alloc))
	fmt.Printf("TotalAlloc           = %v MB\n", bToMb(m.TotalAlloc))
	fmt.Printf("Sys                  = %v MB\n", bToMb(m.Sys))
	fmt.Printf("HeapAlloc            = %v MB\n", bToMb(m.HeapAlloc))
	fmt.Printf("HeapSys              = %v MB\n", bToMb(m.HeapSys))
	fmt.Printf("HeapIdle             = %v MB\n", bToMb(m.HeapIdle))
	fmt.Printf("HeapInuse            = %v MB\n", bToMb(m.HeapInuse))
	fmt.Printf("HeapReleased         = %v MB\n", bToMb(m.HeapReleased))
	fmt.Printf("StackInuse           = %v MB\n", bToMb(m.StackInuse))
	fmt.Printf("StackSys             = %v MB\n", bToMb(m.StackSys))
	fmt.Printf("NumGC                = %v\n", m.NumGC)
	fmt.Printf("NextGC               = %v MB\n", bToMb(m.NextGC))
	fmt.Printf("PauseTotalNs         = %v ms\n", m.PauseTotalNs/1e6)
	fmt.Println()
}

func bToMb(b uint64) uint64 {
	return b / 1024 / 1024
}

func main() {

	    startPprof()

    select {}

	fmt.Println("========== GO RUNTIME ==========")
	fmt.Printf("Go Version           = %s\n", runtime.Version())
	fmt.Printf("GOOS                 = %s\n", runtime.GOOS)
	fmt.Printf("GOARCH               = %s\n", runtime.GOARCH)
	fmt.Printf("Compiler             = %s\n", runtime.Compiler)
	fmt.Printf("NumCPU               = %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS           = %d\n", runtime.GOMAXPROCS(0))
	fmt.Printf("NumGoroutine         = %d\n", runtime.NumGoroutine())
	fmt.Printf("GOROOT               = %s\n", runtime.GOROOT())
	fmt.Println()

	fmt.Println("========== GC SETTINGS ==========")
	gcPercent := debug.SetGCPercent(-1)
	debug.SetGCPercent(gcPercent)

	fmt.Printf("GC Percent           = %d\n", gcPercent)
	fmt.Printf("Memory Limit         = %d MB\n", debug.SetMemoryLimit(-1)/1024/1024)
	fmt.Println()

	printMemStats()

	fmt.Println("========== PROCESS INFO ==========")
	host, _ := os.Hostname()
	fmt.Printf("Hostname             = %s\n", host)
	fmt.Printf("PID                  = %d\n", os.Getpid())
	fmt.Printf("Start Time           = %s\n", time.Now().Format(time.RFC3339))
	fmt.Println()

	fmt.Println("========== ENVIRONMENT ==========")
	fmt.Printf("GOGC                 = %s\n", os.Getenv("GOGC"))
	fmt.Printf("GOMEMLIMIT           = %s\n", os.Getenv("GOMEMLIMIT"))
	fmt.Printf("GOMAXPROCS           = %s\n", os.Getenv("GOMAXPROCS"))
	fmt.Println()

	fmt.Println("========== DONE ==========")
}