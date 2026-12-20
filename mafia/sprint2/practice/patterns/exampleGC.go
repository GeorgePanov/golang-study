package patterns

import (
	"fmt"
	"runtime"
	"time"
)

func printMemStats() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf(
		"Alloc: %d MB | TotalAlloc: %d MB | NumGC: %d\n",
		m.Alloc/1024/1024,
		m.TotalAlloc/1024/1024,
		m.NumGC,
	)
}

func exampleGC() {
	printMemStats()

	for i := 0; i < 100; i++ {
		data := make([]byte, 10*1024*1024)

		// Используем выделенную память
		data[0] = 1

		fmt.Println("Allocated:", i+1, "objects")

		_ = data
	}

	printMemStats()

	// Запускаем GC вручную
	runtime.GC()

	time.Sleep(time.Second)

	printMemStats()
}
