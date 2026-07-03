package middleware

import (
	"fmt"

	"github.com/keszi000/external-readiness-checker/internal/config"
)

type Registry struct {
	factories map[string]Factory
}

func NewRegistry() *Registry {
	registry := &Registry{factories: map[string]Factory{}}
	registry.Register("status-code", NewStatusCode)
	registry.Register("json-field", NewJSONField)
	registry.Register("json-array-min-length", NewJSONArrayMinLength)
	registry.Register("body-contains", NewBodyContains)
	return registry
}

func (r *Registry) Register(name string, factory Factory) {
	r.factories[name] = factory
}

func (r *Registry) Build(cfg config.MiddlewareConfig) (Middleware, error) {
	factory, ok := r.factories[cfg.Name]
	if !ok {
		return nil, fmt.Errorf("unknown middleware %q", cfg.Name)
	}
	return factory(cfg)
}

func (r *Registry) BuildChain(configs []config.MiddlewareConfig) ([]Middleware, error) {
	chain := make([]Middleware, 0, len(configs))
	for _, cfg := range configs {
		mw, err := r.Build(cfg)
		if err != nil {
			return nil, err
		}
		chain = append(chain, mw)
	}
	return chain, nil
}
