package proxyserver

import (
	"fmt"
	"mini-k8s/network/model"
	"net/http"
	"net/http/httputil"
	"net/url"
)

type ProxyController struct {
	*model.ProxyMain
}

func NewProxyMain(num int, min int, max int, proxyPort int, id string, minServices int, maxServices int) *model.ProxyMain {
	return &model.ProxyMain{
		Minport:            min,
		Maxport:            max,
		PortForProxyServer: proxyPort,
		NumberOfServices:   num,
		Cid:                id,
		Registry:           make(map[string]model.ServiceEntry),
		PortsUsed:          []int{},
		MinServices:        minServices,
		MaxServices:        maxServices,
	}
}

func (p *ProxyController) StartMainServer(t *TrafficMetricsModel) {
	port := p.PortForProxyServer
	if port <= 0 {
		port = 80
	}

	proxyHandler := func(w http.ResponseWriter, r *http.Request) {
		t.RecordRequest()

		p.Mu.Lock()
		if len(p.Registry) == 0 {
			p.Mu.Unlock()
			t.RecordFailure()
			http.Error(w, "No backend services available", http.StatusServiceUnavailable)
			return
		}

		var ports []int
		for _, entry := range p.Registry {
			ports = append(ports, entry.Port)
		}
		targetPort := ports[p.Counter%uint64(len(ports))]
		p.Counter++
		p.Mu.Unlock()

		targetURL, _ := url.Parse(fmt.Sprintf("http://localhost:%d", targetPort))
		proxy := httputil.NewSingleHostReverseProxy(targetURL)

		proxy.ModifyResponse = func(resp *http.Response) error {
			if resp.StatusCode >= 200 && resp.StatusCode < 500 {
				t.RecordSuccess()
				fmt.Println(t.SuccessCount)
			} else {
				t.RecordFailure()
			}
			return nil
		}

		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			t.RecordFailure()
			w.WriteHeader(http.StatusBadGateway)
		}

		proxy.ServeHTTP(w, r)
	}

	fmt.Printf("Proxy listening on :%d\n", port)
	_ = http.ListenAndServe(fmt.Sprintf(":%d", port), http.HandlerFunc(proxyHandler))
}
