package routes

import (
	"github.com/go-chi/chi/v5"

	"github.com/the-web3/wallet-chains6-account/cache"
	"github.com/the-web3/wallet-chains6-account/services/http/service"
)

type Routes struct {
	router      *chi.Mux
	svc         service.Service
	enableCache bool
	cache       *cache.LruCache
}

// NewRoutes ... Construct a new route handler instance
func NewRoutes(r *chi.Mux, svc service.Service, enableCache bool, cache *cache.LruCache) Routes {
	return Routes{
		router:      r,
		svc:         svc,
		enableCache: enableCache,
		cache:       cache,
	}
}
