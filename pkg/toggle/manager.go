package toggle

import (
	"log"
	"sync"
	"time"
)

// Manager handles the lifecycle of feature toggles
type Manager struct {
	features map[string]interface{}
	mu       sync.RWMutex
	fetcher  Fetcher
	stopChan chan struct{}
}

func NewManager(fetcher Fetcher) *Manager {
	return &Manager{
		features: make(map[string]interface{}),
		fetcher:  fetcher,
		stopChan: make(chan struct{}),
	}
}

// Start begins the periodic fetching of features
func (m *Manager) Start(interval time.Duration) {
	// Initial fetch
	m.fetchAndApply()

	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				m.fetchAndApply()
			case <-m.stopChan:
				ticker.Stop()
				return
			}
		}
	}()
}

func (m *Manager) Stop() {
	close(m.stopChan)
}

func (m *Manager) fetchAndApply() {
	features, err := m.fetcher.Fetch()
	if err != nil {
		log.Printf("Error fetching features: %v", err)
		return
	}
	m.mu.Lock()
	m.features = features
	m.mu.Unlock()
	log.Println("Features updated")
}

// Get returns the value of a feature toggle
func (m *Manager) Get(key string) interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.features[key]
}

// GetBool returns the boolean value of a feature toggle, or false if missing/wrong type
func (m *Manager) GetBool(key string) bool {
	val := m.Get(key)
	if boolVal, ok := val.(bool); ok {
		return boolVal
	}
	return false
}
