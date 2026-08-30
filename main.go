package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Result struct {
	Index      int           `json:"index"`
	URL        string        `json:"url"`
	StatusCode int           `json:"status_code"`
	Latency    time.Duration `json:"latency"`
	Timestamp  time.Time     `json:"timestamp"`
	Err        error         `json:"error"`
}

func checkURL(index int, url string) Result {
	start := time.Now()
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("HTTP Error:", err)
		return Result{
			Index: index,
			URL:   url,
			Err:   err,
		}
	}

	defer resp.Body.Close()
	latency := time.Since(start)
	return Result{
		Index:      index,
		URL:        url,
		StatusCode: resp.StatusCode,
		Timestamp:  time.Now(),
		Latency:    latency,
	}
}

func loadURLsfrom(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		fmt.Println(err)
		return []string{}
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var urls []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			urls = append(urls, line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}

	return urls
}

func logResult(result Result) {
	file, err := os.OpenFile(
		"log.json",
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	data, err := json.Marshal(result)
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = file.Write(data)
	if err != nil {
		fmt.Println(err)
	}
	file.Write([]byte("\n"))
}

func detectStatusChange(result Result, lastStatus map[int]bool) {
	isUp := result.Err == nil && result.StatusCode >= 200 && result.StatusCode < 400
	previous, exists := lastStatus[result.Index]
	if !exists {
		if isUp {
			fmt.Println("Status: UP ->", result.URL)
		} else {
			fmt.Println("Status: DOWN ->", result.URL)
		}
	} else if previous != isUp {
		if isUp {
			fmt.Println("Status: RECOVERED (UP) ->", result.URL)
		} else {
			fmt.Println("Status: DOWN ->", result.URL)
		}
	}
	lastStatus[result.Index] = isUp
}

func runCycle(lastStatus map[int]bool) {
	urls := loadURLsfrom("urls.txt")

	for idx := range lastStatus {
		if idx >= len(urls) {
			delete(lastStatus, idx)
		}
	}

	var wg sync.WaitGroup
	results := make(chan Result, len(urls))

	for i, url := range urls {
		wg.Add(1)
		go func(index int, u string) {
			defer wg.Done()
			results <- checkURL(index, u)
		}(i, url)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		detectStatusChange(result, lastStatus)
		logResult(result)

		fmt.Println("URL:", result.URL)
		fmt.Println("Status Code:", result.StatusCode)
		fmt.Println("Latency:", result.Latency)
		fmt.Println()
	}
	fmt.Println("------Cycle Complete------")
	fmt.Println()
}

func main() {
	lastStatus := make(map[int]bool)

	runCycle(lastStatus)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		runCycle(lastStatus)
	}
}
