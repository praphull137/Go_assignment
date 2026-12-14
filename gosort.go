// Praphull Kumar Pandey 251ADB002
// Resources used: <every AI tool, website and book you used; details in comments where you used them>
// https://go.dev/tour/flowcontrol/1
// https://go.dev/tour/methods/2
// https://go.dev/doc/effective_go
// https://pkg.go.dev/sync
// https://pkg.go.dev/strconv
// https://www.geeksforgeeks.org/go-language/strings-in-golang/
// i used gpt for understanding the requirements of my assignment and also program structre,some systex and also some inbuilt functions,
//
//	and debugging also..
package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "PraphullKumar"
	StudentSurname = "Pandey"
	StudentID      = "251ADB002"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// TODO
	k := 4
	for k*k < n {
		k++
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// TODO
	if k <= 0 {
		return [][]int{}
	}
	chunks := make([][]int, k)

	chunkSize := len(nums) / k
	remainder := len(nums) % k

	start := 0
	for i := 0; i < k; i++ {
		size := chunkSize
		if i < remainder {
			size++
		}
		end := start + size

		chunks[i] = make([]int, size)
		copy(chunks[i], nums[start:end])

		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// TODO
	res := make([]int, 0, len(a)+len(b))

	i := 0
	j := 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			res = append(res, a[i])
			i++
		} else {
			res = append(res, b[j])
			j++
		}
	}
	for i < len(a) {
		res = append(res, a[i])
		i++
	}
	for j < len(b) {
		res = append(res, b[j])
		j++
	}
	return res
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// TODO
	res := []int{}
	for i := 0; i < len(chunks); i++ {
		res = MergeTwo(res, chunks[i])
	}
	return res
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
	var wg sync.WaitGroup
	for i := 0; i < len(chunks); i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sortFn(chunks[i])
		}(i)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	result := MergeAll(chunks)
	return result
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// TODO
	lines := strings.Split(text, "\n")
	numbers := []int{}
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid number on line %d", i+1)
		}
		numbers = append(numbers, num)
	}
	return numbers, nil
}
