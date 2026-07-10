package main

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// Node represents a network device to monitor
type Node struct {
	Name    string
	Address string
	Status  string
}

// checkNode attempts to connect to the address via TCP
func checkNode(address string) string {
	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return "DOWN 🔴"
	}
	defer conn.Close()
	return "UP 🟢"
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Define nodes to monitor
	nodes := []Node{
		{"Google Public DNS", "8.8.8.8:53", ""},
		{"Cloudflare DNS", "1.1.1.1:53", ""},
		{"GitHub Services", "github.com:443", ""},
		{"Local Gateway", "192.168.1.1:80", ""}, // Change this to your router IP if needed
	}

	var wg sync.WaitGroup
	// Mutex to safely update the slice from different goroutines
	var mu sync.Mutex

	// Start concurrent scans
	for i := range nodes {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			result := checkNode(nodes[idx].Address)
			mu.Lock()
			nodes[idx].Status = result
			mu.Unlock()
		}(i)
	}
	wg.Wait()

	// Simple HTML Response
	fmt.Fprintf(w, "<html><head><title>Node Monitor</title>")
	fmt.Fprintf(w, "<style>body{font-family:sans-serif; background:#f4f4f9; text-align:center;} table{margin:auto; border-collapse:collapse; width:60%%; background:white; box-shadow: 0 4px 8px rgba(0,0,0,0.1);} th,td{padding:15px; border:1px solid #ddd;} th{background:#333; color:white;}</style>")
	fmt.Fprintf(w, "</head><body>")
	fmt.Fprintf(w, "<h1>Network Node Status & Security Monitor</h1>")
	fmt.Fprintf(w, "<table><tr><th>Node Name</th><th>Address:Port</th><th>Status</th></tr>")

	for _, node := range nodes {
		fmt.Fprintf(w, "<tr><td>%s</td><td>%s</td><td><strong>%s</strong></td></tr>", node.Name, node.Address, node.Status)
	}

	fmt.Fprintf(w, "</table>")
	fmt.Fprintf(w, "<p>Refreshed at: %s</p>", time.Now().Format("15:04:05"))
	fmt.Fprintf(w, "<script>setTimeout(function(){ location.reload(); }, 10000);</script>") // Auto-refresh every 10s
	fmt.Fprintf(w, "</body></html>")
}

func main() {
	http.HandleFunc("/", homeHandler)
	port := "8080"
	fmt.Printf("Monitor Dashboard running at http://localhost:%s\n", port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}

// hello
