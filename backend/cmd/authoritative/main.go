package main

import (
	"encoding/json"
	"log"
	"net"
	"os"
	"strings"

	"github.com/miekg/dns"
)

type ZoneData struct {
	SOA   map[string]interface{} `json:"SOA"`
	NS    []string               `json:"NS"`
	A     map[string][]string    `json:"A"`
	AAAA  map[string][]string    `json:"AAAA"`
	CNAME map[string]string      `json:"CNAME"`
}

var zones = make(map[string]ZoneData)

func loadZones(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var data map[string]ZoneData
	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return err
	}

	for domain := range data {
		zones[domain] = data[domain]
	}
	return nil
}

func handleDNS(w dns.ResponseWriter, r *dns.Msg) {
	m := new(dns.Msg)
	m.SetReply(r)
	m.Authoritative = true

	for _, q := range r.Question {
		domain := strings.TrimSuffix(q.Name, ".")
		var zone ZoneData
		var zoneName string
		exists := false
		for z := range zones {
			if domain == z || strings.HasSuffix(domain, "."+z) {
				zone = zones[z]
				zoneName = z
				exists = true
				break
			}
		}
		if !exists {
			m.Rcode = dns.RcodeNameError
			continue
		}

		// Compute relative name
		var relativeName string
		if domain == zoneName {
			relativeName = "@"
		} else {
			relativeName = strings.TrimSuffix(domain, "."+zoneName)
		}
		log.Printf("Query: %s, Domain: %s, Zone: %s, Relative: %s", q.Name, domain, zoneName, relativeName)

		switch q.Qtype {
		case dns.TypeA:
			if ips, ok := zone.A[relativeName]; ok {
				for _, ip := range ips {
					rr := &dns.A{
						Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300},
						A:   net.ParseIP(ip),
					}
					m.Answer = append(m.Answer, rr)
				}
			}
		case dns.TypeAAAA:
			if ips, ok := zone.AAAA[relativeName]; ok {
				for _, ip := range ips {
					rr := &dns.AAAA{
						Hdr:  dns.RR_Header{Name: q.Name, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 300},
						AAAA: net.ParseIP(ip),
					}
					m.Answer = append(m.Answer, rr)
				}
			}
		case dns.TypeCNAME:
			if cname, ok := zone.CNAME[relativeName]; ok {
				rr := &dns.CNAME{
					Hdr:    dns.RR_Header{Name: q.Name, Rrtype: dns.TypeCNAME, Class: dns.ClassINET, Ttl: 300},
					Target: cname,
				}
				m.Answer = append(m.Answer, rr)
			} else {
				log.Printf("CNAME not found for %s (relative: %s)", q.Name, relativeName)
				m.Rcode = dns.RcodeNameError
			}
		case dns.TypeSOA:
			if soa := zone.SOA; soa != nil {
				rr := &dns.SOA{
					Hdr:     dns.RR_Header{Name: q.Name, Rrtype: dns.TypeSOA, Class: dns.ClassINET, Ttl: 300},
					Ns:      soa["ns"].(string),
					Mbox:    soa["mbox"].(string),
					Serial:  uint32(soa["serial"].(float64)),
					Refresh: uint32(soa["refresh"].(float64)),
					Retry:   uint32(soa["retry"].(float64)),
					Expire:  uint32(soa["expire"].(float64)),
					Minttl:  uint32(soa["minttl"].(float64)),
				}
				m.Answer = append(m.Answer, rr)
			}
		case dns.TypeNS:
			for _, ns := range zone.NS {
				rr := &dns.NS{
					Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeNS, Class: dns.ClassINET, Ttl: 300},
					Ns:  ns,
				}
				m.Answer = append(m.Answer, rr)
			}
		}
	}

	w.WriteMsg(m)
}

func main() {
	if err := loadZones("zones/example.com.json"); err != nil {
		log.Fatal("Failed to load zones:", err)
	}

	dns.HandleFunc(".", handleDNS)

	port := ":5353"
	if len(os.Args) > 1 && os.Args[1] == "-port" && len(os.Args) > 2 {
		port = ":" + os.Args[2]
	}

	server := &dns.Server{Addr: port, Net: "udp"}
	log.Printf("Starting authoritative DNS server on %s", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
