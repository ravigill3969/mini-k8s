package proxy

import (
	"mini-k8s/network/model"
	"mini-k8s/network/proxyserver"
)

type ProxyController struct {
	*model.ProxyMain
}

func NewProxyMain(num int, min int, max int, proxyPort int, id string) *model.ProxyMain {
	return &model.ProxyMain{
		Minport:            min,
		Maxport:            max,
		PortForProxyServer: proxyPort,
		NumberOfServices:   num,
		ServiceID:          id,
		Registry:           make(map[string]model.ServiceEntry),
		PortsUsed:          []int{},
	}
}

func (p *ProxyController) ProxyServerMain() {
	proxyserver.StartMainServer(p.ProxyMain)
}
