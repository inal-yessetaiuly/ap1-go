package main

import (
	"flag"
	"fmt"
	"sync"
)

func main() {
	wait := flag.Bool("wait", false, "wait for all goroutines")
	flag.Parse()

	if !*wait {
		for n := 1; n <= 5; n++ {
			go fmt.Println("hello", n)
		}
		fmt.Println("main ends")
		return
	}

	var wg sync.WaitGroup
	for n := 1; n <= 5; n++ {
		wg.Add(1) // Учитываем горутину до запуска.

		go func(number int) {
			defer wg.Done() // Отмечаем её завершение.
			fmt.Println("hello", number)
		}(n)
	}

	wg.Wait() // Ждём завершения всех пяти.
	fmt.Println("main ends")
}
