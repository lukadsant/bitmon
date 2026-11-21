package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"bitmon/pkg/relay"
)

func main() {
	port := 8082
	if envPort := os.Getenv("PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil {
			port = p
		}
	}
	if len(os.Args) > 1 {
		if p, err := strconv.Atoi(os.Args[1]); err == nil {
			port = p
		}
	}

	server := relay.NewServer()
	defer server.Close()

	addr := fmt.Sprintf(":%d", port)

	fmt.Println(`
   ____  _ _                          ____      _             
  | __ )(_) |_ _ __ ___   ___  _ __  |  _ \ ___| | __ _ _   _ 
  |  _ \| | __| '_ ` + "`" + ` _ \ / _ \| '_ \ | |_) / _ \ |/ _` + "`" + ` | | | |
  | |_) | | |_| | | | | | (_) | | | ||  _ <  __/ | (_| | |_| |
  |____/|_|\__|_| |_| |_|\___/|_| |_||_| \_\___|_|\__,_|\__, |
    -- P2P Rendezvous / Cloud Trade Server --            |___/ `)
	fmt.Printf("🚀 Bitmon Cloud Relay ativo na porta %d (%s)\n", port, addr)
	fmt.Printf("📡 Endpoints:\n")
	fmt.Printf("   POST /api/relay/deposit -> Deposita Bitmon (retorna código de 6 dígitos)\n")
	fmt.Printf("   POST /api/relay/claim   -> Resgata Bitmon por código (entrega atômica)\n")
	fmt.Printf("   POST /api/relay/cancel  -> Cancela depósito e restaura monstrinho\n")
	fmt.Printf("   GET  /api/relay/status  -> Estatísticas de trocas ativas\n")
	fmt.Printf("   GET  /health            -> Health check\n\n")

	if err := http.ListenAndServe(addr, server.Handler()); err != nil {
		log.Fatalf("Erro no servidor relay: %v", err)
	}
}
