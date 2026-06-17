package server

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aozorayama45/Traefik/pkg/server/router"
)

// Configuration holds the dynamic configuration data.
type Configuration struct {
	Data map[string]string
}

// Server is the main server struct.
type Server struct {
	currentConfiguration atomic.Value // holds *Configuration
	routerManager        *router.Manager
	mu                   sync.Mutex
	cancel               context.CancelFunc
	ctx                  context.Context
	debounceDuration     time.Duration
	updateCh             chan struct{}
}

// NewServer creates and initializes a new Server.
func NewServer(debounceDuration time.Duration) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{
		routerManager:    router.NewManager(),
		ctx:              ctx,
		cancel:           cancel,
		debounceDuration: debounceDuration,
		updateCh:         make(chan struct{}),
	}
	s.currentConfiguration.Store(&Configuration{})
	go s.debouncedUpdateLoop()
	return s
}

// SwitchConfigs updates the server configuration and cleans up old resources.
func (s *Server) SwitchConfigs(newConfig *Configuration) {
	select {
	case s.updateCh <- struct{}{}:
	default:
	}
}

// debouncedUpdateLoop runs in a separate goroutine and handles debouncing of configuration updates.
func (s *Server) debouncedUpdateLoop() {
	timer := time.NewTimer(s.debounceDuration)
	defer timer.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-s.updateCh:
			if !timer.Stop() {
				<-timer.C
			}
			timer.Reset(s.debounceDuration)
		case <-timer.C:
			s.mu.Lock()
			newConfig := s.currentConfiguration.Load().(*Configuration)
			s.routerManager.Update(newConfig.Data, s.ctx)
			s.mu.Unlock()
		}
	}
}

// Close stops the server and cleans up all resources.
func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancel()
	s.routerManager.Close()
}
