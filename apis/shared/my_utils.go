package shared


type Config struct {
  DSN string
}

func (c *Config) GetDNS() string {
  return c.DSN
}
