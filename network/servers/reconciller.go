package servers

import (
	"fmt"
	"mini-k8s/array"
	"net/http"
	"os"
	"time"
)

func (p *Manager) StartReconciler() {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		for range ticker.C {
			p.Control.Mu.Lock()
			currentCount := len(p.Control.Registry)
			desiredCount := p.Control.NumberOfServices
			p.Control.Mu.Unlock()

			p.CheckHealth()
			p.MonitorAndScale()

			if currentCount < desiredCount {
				fmt.Printf("Watchdog: Gap detected! Have %d, want %d. Starting new...\n", currentCount, desiredCount)
				p.FillGaps(desiredCount - currentCount)
			}

		}
	}()
}

func (p *Manager) FillGaps(count int) {

	requiredServers := count
	portsInUse := p.PortsInUse()

	min := p.Control.Minport
	for min < p.Control.Maxport {
		if array.Has(min, portsInUse) {
			min++
			continue
		}

		p.RunServer(min)
		requiredServers--

		if requiredServers == 0 {
			break
		}
		min++
	}

}

func (p *Manager) CheckHealth() {
	p.Control.Mu.Lock()
	defer p.Control.Mu.Unlock()

	for id, service := range p.Control.Registry {
		curPort := service.Port

		httpUrl := fmt.Sprintf("http://localhost:%d/health", curPort)
		client := http.Client{Timeout: 500 * time.Millisecond}

		resp, err := client.Get(httpUrl)

		if err != nil || resp.StatusCode >= 500 {
			fmt.Printf("Health Check FAILED for %s on port %d. Error: %v\n", id, service.Port, err)
			proc, err := os.FindProcess(service.Pid)
			proc.Kill()
			if err != nil {
				fmt.Println(err)
			}
			delete(p.Control.Registry, id)
			fmt.Println(len(p.Control.Registry))

		} else {
			resp.Body.Close()
		}

	}
}

func (p *Manager) RemoveDeadServer(id string) {
	p.Control.Mu.Lock()
	fmt.Println("water")
	if service, exists := p.Control.Registry[id]; exists {
		proc, err := os.FindProcess(service.Pid)
		proc.Kill()
		if err != nil {
			fmt.Println(err)
		}
	}

	delete(p.Control.Registry, id)

	p.Control.Mu.Unlock()
	fmt.Printf("Cleaned up %s. Reconciler will replace it soon...\n", id)
}

func (p *Manager) PortsInUse() []int {
	var portsInUse []int
	for _, e := range p.Control.Registry {
		portsInUse = append(portsInUse, e.Port)
	}

	return portsInUse
}

func (m *Manager) MonitorAndScale() {
	currTotal, _, currErrors := m.Metrics.GetStats()

	deltaTotal := currTotal - m.LastTotal
	deltaErrors := currErrors - m.LastErrors

	m.LastTotal = currTotal
	m.LastErrors = currErrors

	if deltaTotal < 20 {
		return
	}

	errorRate := (float64(deltaErrors) / float64(deltaTotal)) * 100

	fmt.Printf("Traffic: %.2f RPS | Error Rate: %.2f%%\n", float64(deltaTotal)/2.0, errorRate)
	fmt.Printf("TotalServices: %d\n", m.Control.NumberOfServices)

	if errorRate > 10.0 {
		m.Control.Mu.Lock()
		if m.Control.NumberOfServices < m.Control.MaxServices {
			fmt.Printf("HIGH ERRORS (%.2f%%). Scaling UP to %d servers...\n",
				errorRate, m.Control.NumberOfServices+1)
			m.Control.NumberOfServices++
		}
		m.Control.Mu.Unlock()
	}
}
