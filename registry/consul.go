package registry

import "context"

type ServiceInfo struct {
	Name     string
	Address  string
	Port     int
	Metadata map[string]string
}

type ConsulRegistry struct {
	Address string
}

func NewConsulRegistry(address string) *ConsulRegistry {
	return &ConsulRegistry{Address: address}
}

func (r *ConsulRegistry) Register(ctx context.Context, svc ServiceInfo) error {
	_ = ctx
	_ = svc
	return nil
}

func (r *ConsulRegistry) Deregister(ctx context.Context, name string) error {
	_ = ctx
	_ = name
	return nil
}


