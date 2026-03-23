package proxyserver

import (
	"fmt"
	"mini-k8s/network/model"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func StartMainServer(p *model.ProxyMain) {
	port := p.PortForProxyServer
	if port <= 0 {
		port = 80
	}

	proxyHandler := func(w http.ResponseWriter, r *http.Request) {
		p.Mu.Lock()
		if len(p.Registry) == 0 {
			p.Mu.Unlock()
			http.Error(w, "No backend services available", http.StatusServiceUnavailable)
			return
		}

		var targets []string
		for _, entry := range p.Registry {
			targets = append(targets, fmt.Sprintf("http://localhost:%d", entry.Port))
		}

		targetURL := targets[p.Counter%uint64(len(targets))]
		p.Counter++
		p.Mu.Unlock()

		remote, _ := url.Parse(targetURL)
		proxy := httputil.NewSingleHostReverseProxy(remote)
		proxy.ServeHTTP(w, r)
	}

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Proxy Server listening on %s\n", addr)
	err := http.ListenAndServe(addr, http.HandlerFunc(proxyHandler))

	if err != nil {
		fmt.Printf("CRITICAL ERROR: Could not start Proxy Server: %v\n", err)
	}
}
