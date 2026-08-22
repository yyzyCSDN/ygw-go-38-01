package control

// Settings are the operator-tunable cache settings.
type Settings struct {
	BudgetBytes  int64
	PurgeLimit   int
	RefreshStale bool
}

// DefaultSettings returns the default operator settings.
func DefaultSettings() Settings {
	return Settings{BudgetBytes: 1 << 20, PurgeLimit: 100, RefreshStale: true}
}

// Reload applies new settings to the control surface.
func (c *Control) Reload(s Settings) {
	c.settings = s
}

// Settings returns the current settings.
func (c *Control) Settings() Settings {
	return c.settings
}
