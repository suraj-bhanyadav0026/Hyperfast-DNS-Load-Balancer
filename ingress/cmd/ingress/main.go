package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	lru "github.com/hashicorp/golang-lru"
	"github.com/miekg/dns"
)

type CacheEntry struct {
	Msg       *dns.Msg
	ExpiresAt time.Time
}

var cache, _ = lru.New(1000)

func forwardQuery(q dns.Question, controllerAddr string) (*dns.Msg, error) {
	// Query the controller for backend selection
	resp, err := http.Get(fmt.Sprintf("http://%s/backends", controllerAddr))
	if err != nil {
		log.Printf("Failed to query controller: %v", err)
		// Fallback to hardcoded backend
		backendAddr := "127.0.0.1:5359"
		c := new(dns.Client)
		c.Timeout = 2 * time.Second
		m := new(dns.Msg)
		m.SetQuestion(q.Name, q.Qtype)
		m.RecursionDesired = true
		r, _, err := c.Exchange(m, backendAddr)
		if err != nil {
			return nil, err
		}
		return r, nil
	}
	defer resp.Body.Close()

	var backends []struct {
		ID       string `json:"id"`
		Address  string `json:"address"`
		Port     int    `json:"port"`
		Weight   int    `json:"weight"`
		Healthy  bool   `json:"healthy"`
		LastSeen time.Time `json:"last_seen"`
		Latency  time.Duration `json:"latency"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&backends); err != nil {
		log.Printf("Failed to decode backends: %v", err)
		// Fallback
		backendAddr := "127.0.0.1:5359"
		c := new(dns.Client)
		c.Timeout = 2 * time.Second
		m := new(dns.Msg)
		m.SetQuestion(q.Name, q.Qtype)
		m.RecursionDesired = true
		r, _, err := c.Exchange(m, backendAddr)
		if err != nil {
			return nil, err
		}
		return r, nil
	}

	// Select first healthy backend (simple round-robin)
	var selectedBackend *struct {
		ID       string `json:"id"`
		Address  string `json:"address"`
		Port     int    `json:"port"`
		Weight   int    `json:"weight"`
		Healthy  bool   `json:"healthy"`
		LastSeen time.Time `json:"last_seen"`
		Latency  time.Duration `json:"latency"`
	}
	for _, b := range backends {
		if b.Healthy {
			selectedBackend = &b
			break
		}
	}

	if selectedBackend == nil {
		return nil, fmt.Errorf("no healthy backends available")
	}

	backendAddr := fmt.Sprintf("%s:%d", selectedBackend.Address, selectedBackend.Port)
	log.Printf("Forwarding query to backend: %s", backendAddr)

	c := new(dns.Client)
	c.Timeout = 2 * time.Second

	m := new(dns.Msg)
	m.SetQuestion(q.Name, q.Qtype)
	m.RecursionDesired = true

	r, _, err := c.Exchange(m, backendAddr)
	if err != nil {
		return nil, err
	}

	return r, nil
}

func handleDNS(w dns.ResponseWriter, r *dns.Msg) {
	m := new(dns.Msg)
	m.SetReply(r)

	for _, q := range r.Question {
		cacheKey := fmt.Sprintf("%s_%d", strings.ToLower(q.Name), q.Qtype)

		if cached, ok := cache.Get(cacheKey); ok {
			entry := cached.(CacheEntry)
			if time.Now().Before(entry.ExpiresAt) {
				m.Answer = entry.Msg.Answer
				m.Authoritative = entry.Msg.Authoritative
				break
			} else {
				cache.Remove(cacheKey)
			}
		}

		resp, err := forwardQuery(q, "127.0.0.1:8080")
		if err != nil {
			log.Printf("Failed to forward query: %v", err)
			m.Rcode = dns.RcodeServerFailure
			break
		}

		m.Answer = resp.Answer
		m.Authoritative = resp.Authoritative
		m.Rcode = resp.Rcode

		// Cache the response
		ttl := time.Duration(300) * time.Second // Default TTL
		if len(resp.Answer) > 0 {
			if rr := resp.Answer[0]; rr != nil {
				ttl = time.Duration(rr.Header().Ttl) * time.Second
			}
		}
		cache.Add(cacheKey, CacheEntry{Msg: resp, ExpiresAt: time.Now().Add(ttl)})
	}

	w.WriteMsg(m)
}

func main() {
	dns.HandleFunc(".", handleDNS)

	port := ":5354"
	server := &dns.Server{Addr: port, Net: "udp"}
	log.Printf("Starting ingress DNS server on %s", port)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
