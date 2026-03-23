package servers

import (
	"fmt"
	"mini-k8s/network/model" // Use the model package for the struct
	"mini-k8s/storage"
	"os"
	"os/exec"
)

type MyManager struct {
	*model.ProxyMain
}

func NewManager(data *model.ProxyMain) *MyManager {
	return &MyManager{
		ProxyMain: data,
	}
}

func (p *MyManager) StartServers() {
	path, exist := storage.BinLocationFromContainerID(p.ServiceID)
	if !exist {
		fmt.Println("Binary path not found for Cid:", p.ServiceID)
		return
	}
	p.BinPath = path

	if p.Maxport-p.Minport+1 < p.NumberOfServices {
		fmt.Printf("Either add %d more ports or reduce the count of services to %d", p.NumberOfServices-p.Maxport-p.Minport+1, p.Maxport-p.Minport+1)
		return
	}

	count := 0
	for curPort := p.Minport; curPort <= p.Maxport && count < p.NumberOfServices; curPort++ {
		if p.RunServer(curPort) {
			count++
		} else {
			fmt.Printf("Failed to start service on port: %d\n", curPort)
		}
	}

	fmt.Printf("Total servers started: %d\n", count)
	
	go p.StartReconciler()
}

func (p *MyManager) RunServer(port int) bool {
	cmd := exec.Command(p.BinPath)
	cmd.Env = append(os.Environ(), fmt.Sprintf("PORT=%d", port), fmt.Sprintf("SERVERINDEXNUMBER=%d", 9))

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		fmt.Println("Error starting binary:", err)
		return false
	}

	uniqueID := fmt.Sprintf("%s-%d", p.ServiceID, port)
	p.AddServiceToRegistry(uniqueID, port, cmd.Process.Pid)

	return true
}

func (p *MyManager) AddServiceToRegistry(id string, port int, pid int) {
	p.Mu.Lock()
	defer p.Mu.Unlock()

	p.Registry[id] = model.ServiceEntry{
		ID:   id,
		Port: port,
		Pid:  pid,
	}

	fmt.Printf("[%s] Registered on port %d (PID: %d)\n", id, port, pid)
}

func (p *MyManager) KillServerByPort(cid string, port int) {
	uniqueID := fmt.Sprintf("%s-%d", p.ServiceID, port)
	p.Mu.Lock()
	pid, exists := p.Registry[uniqueID]
	p.Mu.Unlock()

	if !exists {
		fmt.Printf("No server found on port %d\n", port)
		return
	}

	fmt.Printf("Killing server on port %d (PID: %d)...\n", port, pid)

	r := p.Registry[uniqueID]
	process, err := os.FindProcess(r.Pid)
	if err == nil {
		process.Kill()
	}

	p.Mu.Lock()
	delete(p.Registry, uniqueID)
	p.Mu.Unlock()
}
