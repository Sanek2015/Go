package syncs

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func FakeSiteSearching(urls []string) {
	start := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	var results []string
	for _, url := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			siteStart := time.Now()
			delay := time.Duration(1+rand.IntN(5)) * time.Second
			time.Sleep(delay)
			res := fmt.Sprintf("Site %s checked, time:%.2f", u, time.Since(siteStart).Seconds())
			mu.Lock()
			results = append(results, res)
			mu.Unlock()
		}(url)
	}
	wg.Wait()
	for _, r := range results {
		fmt.Println(r)
	}
	fmt.Printf("Проверено: %d; Затрачено времени: %.2f секунд", len(results), time.Since(start).Seconds())
}
