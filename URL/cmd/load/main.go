package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	target := flag.String("url", "", "полный адрес короткой ссылки, например http://127.0.0.1:8090/1OWip6")
	workers := flag.Int("c", 100, "число горутин")
	total := flag.Int("n", 5000, "число запросов")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут одного запроса")
	flag.Parse()

	if *target == "" || *workers < 1 || *total < 1 {
		fmt.Fprintln(os.Stderr, "нужны -url, -c > 0 и -n > 0")
		os.Exit(2)
	}

	client := &http.Client{
		Timeout: *timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{
			MaxIdleConns:        *workers,
			MaxIdleConnsPerHost: *workers,
			MaxConnsPerHost:     *workers,
			IdleConnTimeout:     30 * time.Second,
		},
	}

	latencies := make([]time.Duration, *total)
	var statuses sync.Map
	var failures atomic.Int64
	var next atomic.Int64

	start := time.Now()
	var wg sync.WaitGroup
	wg.Add(*workers)
	for range *workers {
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= *total {
					return
				}
				began := time.Now()
				resp, err := client.Get(*target)
				if err != nil {
					latencies[i] = -1
					failures.Add(1)
					continue
				}
				latencies[i] = time.Since(began)
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				bump(&statuses, resp.StatusCode)
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	ok := make([]time.Duration, 0, *total)
	for _, lat := range latencies {
		if lat >= 0 {
			ok = append(ok, lat)
		}
	}
	sort.Slice(ok, func(i, j int) bool { return ok[i] < ok[j] })

	fmt.Printf("адрес:        %s\n", *target)
	fmt.Printf("запросы:      %d\n", *total)
	fmt.Printf("горутины:     %d\n", *workers)
	fmt.Printf("время:        %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("RPS:          %.0f\n", float64(*total)/elapsed.Seconds())
	fmt.Printf("ошибки:       %d (%.2f%%)\n", failures.Load(), 100*float64(failures.Load())/float64(*total))
	fmt.Printf("коды:\n")
	statuses.Range(func(code, count any) bool {
		fmt.Printf("  %d: %d\n", code, count.(*atomic.Int64).Load())
		return true
	})
	if len(ok) > 0 {
		fmt.Printf("p50:          %s\n", percentile(ok, 0.50).Round(time.Microsecond))
		fmt.Printf("p99:          %s\n", percentile(ok, 0.99).Round(time.Microsecond))
		fmt.Printf("max:          %s\n", ok[len(ok)-1].Round(time.Microsecond))
	}
}

func bump(statuses *sync.Map, code int) {
	value, _ := statuses.LoadOrStore(code, new(atomic.Int64))
	value.(*atomic.Int64).Add(1)
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 1 {
		return sorted[0]
	}
	idx := int(float64(len(sorted)-1) * p)
	return sorted[idx]
}
