package main

import (
	"fmt"
	"time"

	"github.com/aozorayama45/Traefik/pkg/server"
)

func main() {
	s := server.NewServer()
	defer s.Close()

	// Perform some configuration switches
	for i := 0; i < 10; i++ {
		s.SwitchConfigs(&server.Configuration{
			Data: map[string]string{
				"route": fmt.Sprintf("route-%d", i),
			},
		})
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("Server is still running")
}
