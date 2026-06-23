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
	watchChan            chan struct{}
	debounceDuration     time.Duration
}

// NewServer creates and initializes a new Server.
func NewServer(debounceDuration time.Duration) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{
		routerManager:    router.NewManager(),
		ctx:              ctx,
		cancel:           cancel,
		watchChan:        make(chan struct{}),
		debounceDuration: debounceDuration,
	}
	s.currentConfiguration.Store(&Configuration{})
	return s
}

// SwitchConfigs updates the server configuration and cleans up old resources.
func (s *Server) SwitchConfigs(newConfig *Configuration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Store the new configuration
	s.currentConfiguration.Store(newConfig)

	// Update the router manager with the new configuration
	s.routerManager.Update(newConfig.Data, s.ctx)
}

// StartWatch starts watching for configuration changes.
func (s *Server) StartWatch() {
	go func() {
		tick := time.NewTicker(s.debounceDuration)
		defer tick.Stop()

		var pending bool
		for {
			select {
			case <-s.watchChan:
				pending = true
			case <-tick.C:
				if pending {
					pending = false
					s.mu.Lock()
					config := s.currentConfiguration.Load().(*Configuration)
					s.mu.Unlock()
					s.routerManager.Update(config.Data, s.ctx)
				}
			case <-s.ctx.Done():
				return
			}
		}
	}()
}

// NotifyWatchChan notifies the watch channel of a configuration change.
func (s *Server) NotifyWatchChan() {
	select {
	case s.watchChan <- struct{}{}:
	default:
	}
}

// Close stops the server and cleans up all resources.
func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancel()
	s.routerManager.Close()
}
