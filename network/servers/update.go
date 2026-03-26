package servers

import (
	"fmt"
	"mini-k8s/validate"
)

// update min services
func (m *Manager) UpdateMinimunServers(minservers int) {
	m.Control.Mu.Lock()
	err := validate.ValidateConfig(m.Control.Minport, m.Control.Maxport, minservers, m.Control.MaxServices)

	if err != nil {
		fmt.Println("Error: While updaing max port ", err)
		return
	}
	m.Control.MinServices = minservers
	defer m.Control.Mu.Unlock()
}

func (m *Manager) UpdateMaximumServers(maxservers int) {
	m.Control.Mu.Lock()
	err := validate.ValidateConfig(m.Control.Minport, m.Control.Maxport, m.Control.MinServices, maxservers)

	if err != nil {
		fmt.Println("Error: While updaing max port ", err)
		return
	}
	m.Control.MaxServices = maxservers
	defer m.Control.Mu.Unlock()
}

func (m *Manager) UpdateMaxPorts(maxPort int) {
	m.Control.Mu.Lock()

	err := validate.ValidateConfig(m.Control.Minport, maxPort, m.Control.MinServices, m.Control.MaxServices)

	if err != nil {
		fmt.Println("Error: While updaing max port ", err)
		return
	}

	m.Control.Maxport = maxPort

	defer m.Control.Mu.Unlock()
}

func (m *Manager) UpdateMinPorts(minPort int) {
	m.Control.Mu.Lock()
	err := validate.ValidateConfig(minPort, m.Control.Maxport, m.Control.MinServices, m.Control.MaxServices)

	if err != nil {
		fmt.Println("Error: While updaing max port ", err)
		return
	}
	m.Control.Minport = minPort

	defer m.Control.Mu.Unlock()
}
