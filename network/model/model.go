package model

import "sync"

type ServiceEntry struct {
	ID   string
	Port int
	Pid  int
}

type ProxyMain struct {
	Minport            int
	Maxport            int
	PortForProxyServer int
	NumberOfServices   int
	Cid                string
	PortsUsed          []int
	BinPath            string
	Registry           map[string]ServiceEntry
	Mu                 sync.Mutex
	Counter            uint64
	MinServices        int
	MaxServices        int
}
