package lb

import (
	"sync/atomic"

	"github.com/RiosHectorM/gopherload/internal/models"
)

type ServerPool struct {
	Backends []*models.Backend
	current  uint64
}

// AddBackend añade un servidor al pool
func (s *ServerPool) AddBackend(b *models.Backend) {
	s.Backends = append(s.Backends, b)
}

// GetNextServer obtiene el siguiente servidor vivo usando Round Robin atómico
func (s *ServerPool) GetNextServer() *models.Backend {
	// Incrementamos el contador de forma atómica para evitar colisiones
	next := atomic.AddUint64(&s.current, uint64(1))
	len := uint64(len(s.Backends))

	// Buscamos un servidor vivo
	for i := 0; i < int(len); i++ {
		idx := (next + uint64(i)) % len
		if s.Backends[idx].IsAlive() {
			return s.Backends[idx]
		}
	}
	return nil
}
