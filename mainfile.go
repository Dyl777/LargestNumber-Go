package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"time"
)


func bubbleSortImplementation(numbers []int) []int {
	n := len(numbers)
	
	sorted := make([]int, n)
	copy(sorted, numbers)

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if sorted[j] > sorted[j+1] {
				
				temp := []int{sorted[j+1], sorted[j]}
				sorted[j], sorted[j+1] = temp[0], temp[1]
			}
		}
	}

	return sorted
}


func findKthLargest(numbers []int, k int) int {
	if len(numbers) == 0 || k < 1 || k > len(numbers) {
		return 0
	}
	return numbers[len(numbers)-k] 
}

// Function to measure performance
func measurePerformance(numbers []int, k int) (kthLargest int, elapsedNano int64, memUsedBytes uint64) {
	
	var memBefore runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	
	start := time.Now()

	
	sorted := bubbleSortImplementation(numbers)

	
	elapsedNano = time.Since(start).Nanoseconds()

	
	var memAfter runtime.MemStats
	runtime.ReadMemStats(&memAfter)
	memUsedBytes = memAfter.Alloc - memBefore.Alloc

	
	kthLargest = findKthLargest(sorted, k)

	return
}

func main() {
	
	size := 5000
	numbers := make([]int, size)
	for i := 0; i < size; i++ {
		numbers[i] = rand.Intn(10000)
	}

	k := 5 

	kthLargest, elapsedNano, memUsedBytes := measurePerformance(numbers, k)

	fmt.Println("The", k, "th largest number is:", kthLargest)
	fmt.Println("Time taken (ns):", elapsedNano)
	fmt.Println("Memory used (bytes):", memUsedBytes)
}
