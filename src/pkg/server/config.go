package server

type ServerConfig struct {
	Addr string
	Port string
}

func NewServerConfig(addr, port string) *ServerConfig {
	return &ServerConfig{addr, port}
}

func (c ServerConfig) GetUrl() string {
	return c.Addr + ":" + c.Port
}
