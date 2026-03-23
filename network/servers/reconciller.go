package servers

import (
	"fmt"
	"mini-k8s/array"
	"net/http"
	"os"
	"time"
)

func (p *MyManager) StartReconciler() {
	go func() {
		ticker := time.NewTicker(2 * time.Second) // Check every 2 seconds
		for range ticker.C {
			p.Mu.Lock()
			currentCount := len(p.Registry)
			desiredCount := p.NumberOfServices
			p.Mu.Unlock()

			// 2. The Self-Healing Check
			p.CheckHealth()

			// 3. The Scaling Check
			if currentCount < desiredCount {
				fmt.Printf("Watchdog: Gap detected! Have %d, want %d. Starting new...\n", currentCount, desiredCount)
				p.FillGaps(desiredCount - currentCount)
			}
		}
	}()
}

func (p *MyManager) FillGaps(count int) {

	requiredServers := count
	portsInUse := p.PortsInUse()

	min := p.Minport
	for min < p.Maxport {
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

func (p *MyManager) CheckHealth() {
	p.Mu.Lock()
	defer p.Mu.Unlock()

	for id, service := range p.Registry {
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
			delete(p.Registry, id)
			fmt.Println(len(p.Registry))

		} else {
			resp.Body.Close()
		}

	}
}

func (p *MyManager) RemoveDeadServer(id string) {
	p.Mu.Lock()
	fmt.Println("water")
	if service, exists := p.Registry[id]; exists {
		proc, err := os.FindProcess(service.Pid)
		proc.Kill()
		if err != nil {
			fmt.Println(err)
		}
	}

	delete(p.Registry, id)

	p.Mu.Unlock()
	fmt.Printf("Cleaned up %s. Reconciler will replace it soon...\n", id)
}

func (p *MyManager) PortsInUse() []int {
	var portsInUse []int
	for _, e := range p.Registry {
		portsInUse = append(portsInUse, e.Port)
	}

	return portsInUse
}
