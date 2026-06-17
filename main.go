package main

import (
	"fmt"
	"log"

	"github.com/miekg/dns"
)

// Define custom DNS records for our server
var records = map[string]string{
	"example.local.": "192.168.1.100",
	"myservice.lan.": "10.0.0.5",
	"tianshan.ca.": "192.168.40.185",
}

func parseQuery(m *dns.Msg) {
	for _, q := range m.Question {
		if q.Qtype == dns.TypeA {
			log.Printf("Query received for: %s", q.Name)
			
			// Lookup the IP from our record map
			fmt.Printf("parseQuery=%#v\n", q.Name)
			ip, found := records[q.Name]
			if found {
				// Construct the corresponding A record response
				rr, err := dns.NewRR(fmt.Sprintf("%s A %s", q.Name, ip))
				if err == nil {
					m.Answer = append(m.Answer, rr)
				}
			} else {
				log.Printf("No record found for %s", q.Name)
			}
		}
	}
}

func handleDNSRequest(w dns.ResponseWriter, r *dns.Msg) {
	m := new(dns.Msg)
	m.SetReply(r)
	m.Compress = false

	switch r.Opcode {
	case dns.OpcodeQuery:
		parseQuery(m)
	}

	// Write the final response back to the client
	w.WriteMsg(m)
}

func main() {
	// Attach the request handler function
	dns.HandleFunc(".", handleDNSRequest)

	// Configure the UDP server to listen on port 53
	port := 9353 // Using 5353 for testing without needing root privileges
	server := &dns.Server{Addr: fmt.Sprintf(":%d", port), Net: "udp"}
	
	log.Printf("Starting DNS server on port %d...", port)
	err := server.ListenAndServe()
	defer server.Shutdown()
	
	if err != nil {
		log.Fatalf("Failed to start server: %s", err.Error())
	}
}

