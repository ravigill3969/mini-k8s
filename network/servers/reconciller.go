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
		ticker := time.NewTicker(1 * time.Second)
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

	rps := float64(deltaTotal) / 2.0

	fmt.Printf("Traffic: %.2f RPS | Services: %d\n", rps, m.Control.NumberOfServices)

	m.Control.Mu.Lock()
	defer m.Control.Mu.Unlock()

	if deltaTotal >= 20 {
		errorRate := (float64(deltaErrors) / float64(deltaTotal)) * 100

		if errorRate > 10.0 || rps/float64(m.Control.NumberOfServices) > 300 {
			if m.Control.NumberOfServices < m.Control.MaxServices {
				fmt.Printf("Scaling UP: Error Rate %.2f%% or High Load\n", errorRate)
				m.Control.NumberOfServices++
				return
			}
		}
	}

	if rps < 5.0 && m.Control.NumberOfServices > m.Control.MinServices {
		fmt.Printf("LOW TRAFFIC (%.2f RPS). Scaling DOWN to %d...\n", rps, m.Control.NumberOfServices-1)
		m.Control.NumberOfServices--
	}
}
