package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
)

// Estrutura para gerenciar os nós
type LoadBalancer struct {
	targets []*url.URL
	mutex   sync.Mutex
	current int
}

// Algoritmo Round Robin: Seleciona o próximo nó da lista
func (lb *LoadBalancer) getNextTarget() *url.URL {
	lb.mutex.Lock()
	defer lb.mutex.Unlock()

	target := lb.targets[lb.current]
	lb.current = (lb.current + 1) % len(lb.targets)
	return target
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	target := lb.getNextTarget()
	fmt.Printf("Direcionando requisição para: %s\n", target)

	// Cria um Proxy reverso para encaminhar a requisição original
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ServeHTTP(w, r)
}

func main() {
	// Definição dos nós internos (containers Docker)
	nodes := []string{
		"http://node1:80",
		"http://node2:80",
	}

	targets := make([]*url.URL, len(nodes))
	for i, addr := range nodes {
		u, _ := url.Parse(addr)
		targets[i] = u
	}

	lb := &LoadBalancer{targets: targets}

	fmt.Println("Load Balancer rodando na porta 80...")
	http.ListenAndServe(":80", lb)
}