package batch

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Book struct {
	ID    int
	Title string
	Year  int
}

func Generate(n int) []Book {
	books := make([]Book, n) // Готовим срез на n книг.

	for i := range books {
		books[i] = Book{
			ID:    i + 1, // Индексы идут с 0, а ID с 1.
			Title: fmt.Sprintf("Book %d", i+1),
			Year:  1950 + i%76, // Годы повторяются от 1950 до 2025.
		}
	}

	return books
}

func CountSequential(books []Book, after int) int {
	total := 0

	for _, book := range books { // Берём по одной книге.
		if book.Year > after {
			total++ // Прибавляем 1, если книга вышла после указанного года.
		}
	}

	return total
}

func CountChannels(ctx context.Context, books []Book, after, workers int) (int, error) {
	return CountChannelsWithDelay(ctx, books, after, workers, 0)
}

func CountChannelsWithDelay(ctx context.Context, books []Book, after, workers int, delay time.Duration) (int, error) {

	if workers < 1 {
		return 0, fmt.Errorf("workers must be at least 1")
	}
	jobs := make(chan Book)   // Сюда отправляем книги.
	results := make(chan int) // Сюда работники отправляют по 1 за совпадение.
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1) // Учитываем работника до запуска.
		go func() {
			defer wg.Done() // Сообщаем о завершении, даже при раннем return.

			for book := range jobs {
				if delay > 0 {
					time.Sleep(delay)
				}
				if book.Year <= after {
					continue
				}

				select {
				case results <- 1:
				case <-ctx.Done():
					return // Выходим, если работу отменили.
				}
			}
		}()
	}

	go func() {
		defer close(jobs) // Раздающий закрывает jobs, когда заканчивает.
		for _, book := range books {
			select {
			case jobs <- book:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()      // Ждём, пока закончат все работники.
		close(results) // Теперь никто больше не отправит результат.
	}()

	total := 0
	for result := range results {
		total += result
	}

	return total, ctx.Err()
}

func CountMutex(books []Book, after, workers int) int {
	if workers <= 1 {
		return CountSequential(books, after)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0

	size := (len(books)-1)/workers + 1 // Размер части с округлением вверх.

	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))
		wg.Add(1)

		go func(part []Book) {
			defer wg.Done()

			for _, book := range part {
				if book.Year > after {
					mu.Lock()   // Получаем доступ к счётчику.
					total++     // Увеличиваем общий счётчик.
					mu.Unlock() // Освобождаем доступ.
				}
			}
		}(books[start:end]) // Передаём горутине её часть книг.
	}

	wg.Wait() // Ждём, пока все части будут обработаны.
	return total
}
