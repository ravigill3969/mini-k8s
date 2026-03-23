package servers

import (
	"fmt"
	"mini-k8s/network/model" // Use the model package for the struct
	"mini-k8s/network/proxyserver"
	"mini-k8s/storage"
	"os"
	"os/exec"
)

type Manager struct {
	Control    *model.ProxyMain
	Metrics    *proxyserver.TrafficMetricsModel
	LastTotal  uint64
	LastErrors uint64
}

// Pass everything in here
func NewManager(data *model.ProxyMain, metrics *proxyserver.TrafficMetricsModel) *Manager {
	return &Manager{
		Control: data,
		Metrics: metrics,
	}
}

func (p *Manager) StartServers() {
	path, exist := storage.BinLocationFromContainerID(p.Control.Cid)
	if !exist {
		fmt.Println("Binary path not found for Cid:", p.Control.Cid)
		return
	}
	p.Control.BinPath = path

	count := 0
	for curPort := p.Control.Minport; curPort <= p.Control.Maxport && count < p.Control.MinServices; curPort++ {
		if p.RunServer(curPort) {
			count++
		} else {
			fmt.Printf("Failed to start service on port: %d\n", curPort)
		}
	}

	p.Control.NumberOfServices = count
	fmt.Printf("Total servers started: %d\n", count)

	go p.StartReconciler()
}

func (p *Manager) RunServer(port int) bool {
	cmd := exec.Command(p.Control.BinPath)
	cmd.Env = []string{
		fmt.Sprintf("PORT=%d", port),
		fmt.Sprintf("SERVERINDEXNUMBER=%d", 9),
		"PATH=" + os.Getenv("PATH"),
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		fmt.Println("Error starting binary:", err)
		return false
	}

	uniqueID := fmt.Sprintf("%s-%d", p.Control.Cid, port)
	p.AddServiceToRegistry(uniqueID, port, cmd.Process.Pid)

	return true
}

func (p *Manager) AddServiceToRegistry(id string, port int, pid int) {
	p.Control.Mu.Lock()
	defer p.Control.Mu.Unlock()

	p.Control.Registry[id] = model.ServiceEntry{
		ID:   id,
		Port: port,
		Pid:  pid,
	}

	fmt.Printf("[%s] Registered on port %d (PID: %d)\n", id, port, pid)
}

func (p *Manager) KillServerByPort(cid string, port int) {
	uniqueID := fmt.Sprintf("%s-%d", p.Control.Cid, port)
	p.Control.Mu.Lock()
	pid, exists := p.Control.Registry[uniqueID]
	p.Control.Mu.Unlock()

	if !exists {
		fmt.Printf("No server found on port %d\n", port)
		return
	}

	fmt.Printf("Killing server on port %d (PID: %d)...\n", port, pid)

	r := p.Control.Registry[uniqueID]
	process, err := os.FindProcess(r.Pid)
	if err == nil {
		process.Kill()
	}

	p.Control.Mu.Lock()
	delete(p.Control.Registry, uniqueID)
	p.Control.Mu.Unlock()
}
