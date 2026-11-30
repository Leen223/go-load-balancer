package main

import (
"flag"
"fmt"
"log"
"net/http"
)

func main() {
port := flag.String("port", "9001", "port for this backend")
flag.Parse()

http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
fmt.Fprintf(w, "Hello from backend :%s\n", *port)
})

log.Printf("backend listening on :%s", *port)
log.Fatal(http.ListenAndServe(":"+*port, nil))
}
