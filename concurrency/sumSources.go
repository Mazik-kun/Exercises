package main

import "sync"

func SumSources(a, b <-chan int) (int, int) {
	if a == b {
		sum := 0
		for v := range a {
			sum += v
		}
		return sum, sum
	}

	var aSum, bSum int
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for v := range a {
			aSum += v
		}
	}()

	go func() {
		defer wg.Done()
		for v := range b {
			bSum += v
		}
	}()

	wg.Wait()
	return aSum, bSum
}