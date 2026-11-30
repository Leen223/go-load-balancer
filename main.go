package main

import (
"encoding/json"
"flag"
"log"
"net"
"net/http"
"net/http/httputil"
"net/url"
"strings"
"sync"
"sync/atomic"
"time"
)

type Backend struct {
URL      *url.URL
Proxy    *httputil.ReverseProxy
requests atomic.Uint64

mu    sync.RWMutex
alive bool
}

func (b *Backend) SetAlive(v bool) {
b.mu.Lock()
b.alive = v
b.mu.Unlock()
}

func (b *Backend) IsAlive() bool {
b.mu.RLock()
defer b.mu.RUnlock()
return b.alive
}

type Pool struct {
backends []*Backend
counter  uint64
}

func (p *Pool) Next() *Backend {
n := uint64(len(p.backends))
for i := uint64(0); i < n; i++ {
idx := atomic.AddUint64(&p.counter, 1) % n
if b := p.backends[idx]; b.IsAlive() {
return b
}
}
return nil
}

func (p *Pool) HealthCheck(interval time.Duration) {
ticker := time.NewTicker(interval)
defer ticker.Stop()
for ; ; <-ticker.C {
for _, b := range p.backends {
conn, err := net.DialTimeout("tcp", b.URL.Host, 2*time.Second)
alive := err == nil
if conn != nil {
conn.Close()
}
if alive != b.IsAlive() {
log.Printf("backend %s alive=%v", b.URL, alive)
}
b.SetAlive(alive)
}
}
}

func (p *Pool) ServeHTTP(w http.ResponseWriter, r *http.Request) {
b := p.Next()
if b == nil {
http.Error(w, "no backend available", http.StatusServiceUnavailable)
return
}
b.requests.Add(1)
log.Printf("%s %s -> %s", r.Method, r.URL.Path, b.URL)
b.Proxy.ServeHTTP(w, r)
}

// MetricsHandler returns the state and request count of every backend as JSON.
func (p *Pool) MetricsHandler(w http.ResponseWriter, r *http.Request) {
type backendStats struct {
URL      string `json:"url"`
Alive    bool   `json:"alive"`
Requests uint64 `json:"requests"`
}
stats := make([]backendStats, 0, len(p.backends))
for _, b := range p.backends {
stats = append(stats, backendStats{
URL:      b.URL.String(),
Alive:    b.IsAlive(),
Requests: b.requests.Load(),
})
}
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(stats)
}

func newBackend(raw string) *Backend {
u, err := url.Parse(raw)
if err != nil {
log.Fatalf("bad backend url %q: %v", raw, err)
}
b := &Backend{URL: u, alive: true}
proxy := httputil.NewSingleHostReverseProxy(u)
proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
log.Printf("proxy error for %s: %v", u, err)
b.SetAlive(false)
http.Error(w, "bad gateway", http.StatusBadGateway)
}
b.Proxy = proxy
return b
}

func main() {
port := flag.String("port", "8090", "port for the load balancer")
list := flag.String("backends", "http://localhost:9001,http://localhost:9002,http://localhost:9003", "comma-separated backend URLs")
interval := flag.Duration("interval", 5*time.Second, "health check interval")
flag.Parse()

pool := &Pool{}
for _, raw := range strings.Split(*list, ",") {
pool.backends = append(pool.backends, newBackend(strings.TrimSpace(raw)))
}

go pool.HealthCheck(*interval)

mux := http.NewServeMux()
mux.HandleFunc("/metrics", pool.MetricsHandler)
mux.HandleFunc("/dashboard", dashboardHandler)
mux.Handle("/", pool)

log.Printf("load balancer listening on :%s with %d backends", *port, len(pool.backends))
log.Fatal(http.ListenAndServe(":"+*port, mux))
}
