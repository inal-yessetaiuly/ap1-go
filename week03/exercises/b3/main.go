package main

import "fmt"

func main() {
	// Способ 1. Буфер вмещает одно сообщение.
	buffered := make(chan string, 1)
	buffered <- "ping"
	fmt.Println("buffer:", <-buffered)

	// Способ 2. Отправляем в одной горутине, читаем в другой.
	unbuffered := make(chan string)
	go func() {
		unbuffered <- "ping"
	}()
	fmt.Println("goroutine:", <-unbuffered)
}
