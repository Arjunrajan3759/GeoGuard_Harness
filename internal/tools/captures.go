package tools

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/captures"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

// NewWithCaptures injects a host-only snapshot registry. New remains static-only.
// No registration operation is advertised or accepted by the tool dispatcher.
func NewWithCaptures(cfg *config.Config, logger *audit.Logger, registry *captures.Registry) (*Dispatcher, error) {
	if registry == nil {
		return nil, &gerr.Error{Code: gerr.ConfigError, Message: "nil captures registry; try a host-created captures.Registry"}
	}
	d, err := New(cfg, logger)
	if err != nil {
		return nil, err
	}
	d.captures = registry
	return d, nil
}
