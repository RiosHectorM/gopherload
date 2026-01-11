package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/RiosHectorM/gopherload/internal/lb"
	"github.com/RiosHectorM/gopherload/internal/models"
)

func main() {
	serverList := []string{
		"http://localhost:8081",
		"http://localhost:8082",
	}

	pool := lb.ServerPool{}

	for _, s := range serverList {
		endpoint, _ := url.Parse(s)
		proxy := httputil.NewSingleHostReverseProxy(endpoint)

		pool.AddBackend(&models.Backend{
			URL:          endpoint,
			Alive:        true,
			ReverseProxy: proxy,
		})
	}

	server := http.Server{
		Addr: ":8080",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peer := pool.GetNextServer()
			if peer != nil {
				peer.ReverseProxy.ServeHTTP(w, r)
				return
			}
			http.Error(w, "Service not available", http.StatusServiceUnavailable)
		}),
	}

	fmt.Println("GopherLoad balanceando en http://localhost:8080")
	server.ListenAndServe()
}
