package main

import (
	"fmt"
	"time"

	"github.com/aozorayama45/Traefik/pkg/server"
)

func main() {
	s := server.NewServer(50 * time.Millisecond)
	defer s.Close()

	s.StartWatch()

	for i := 0; i < 10; i++ {
		s.SwitchConfigs(&server.Configuration{
			Data: map[string]string{
				"route": fmt.Sprintf("route-%d", i),
			},
		})
		s.NotifyWatchChan()
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("Hello, Bounty Hunter!")
}
