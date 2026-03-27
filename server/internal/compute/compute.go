package compute

import "sync"

// ParallelSum обчислює суму елементів масиву з використанням заданої кількості воркерів.
func ParallelSum(numbers []int32, workers int) int64 {
	if len(numbers) == 0 {
		return 0
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(numbers) {
		workers = len(numbers)
	}

	chunk := (len(numbers) + workers - 1) / workers
	partSums := make(chan int64, workers)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		start := i * chunk
		if start >= len(numbers) {
			break
		}
		end := start + chunk
		if end > len(numbers) {
			end = len(numbers)
		}

		wg.Add(1)
		go func(a, b int) {
			defer wg.Done()
			var s int64
			for _, v := range numbers[a:b] {
				s += int64(v)
			}
			partSums <- s
		}(start, end)
	}

	go func() {
		wg.Wait()
		close(partSums)
	}()

	var total int64
	for s := range partSums {
		total += s
	}
	return total
}

