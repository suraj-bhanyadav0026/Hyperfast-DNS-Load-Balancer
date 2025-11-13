package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/miekg/dns"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: go run main.go <target_ip> <qps> <duration_seconds>")
		os.Exit(1)
	}

	targetIP := os.Args[1]
	qps, _ := strconv.Atoi(os.Args[2])
	duration, _ := strconv.Atoi(os.Args[3])

	c := new(dns.Client)
	c.Timeout = 1 * time.Second

	m := new(dns.Msg)
	m.SetQuestion("www.example.com.", dns.TypeA)
	m.RecursionDesired = true

	endTime := time.Now().Add(time.Duration(duration) * time.Second)
	queryCount := 0
	errorCount := 0

	ticker := time.NewTicker(time.Second / time.Duration(qps))
	defer ticker.Stop()

	for time.Now().Before(endTime) {
		select {
		case <-ticker.C:
			go func() {
				_, _, err := c.Exchange(m, targetIP+":53")
				if err != nil {
					errorCount++
				}
				queryCount++
			}()
		}
	}

	time.Sleep(1 * time.Second) // Wait for pending queries

	fmt.Printf("Load test completed:\n")
	fmt.Printf("Total queries: %d\n", queryCount)
	fmt.Printf("Errors: %d\n", errorCount)
	fmt.Printf("QPS: %.2f\n", float64(queryCount)/float64(duration))
}
