package main

import (
	"fmt"
	"time"

	"github.com/aozorayama45/Traefik/pkg/server"
)

func main() {
	s := server.NewServer(50 * time.Millisecond)
	defer s.Close()

	s.SwitchConfigs(&server.Configuration{
		Data: map[string]string{
			"test": "config",
		},
	})

	fmt.Println("Hello, Bounty Hunter!")
}
