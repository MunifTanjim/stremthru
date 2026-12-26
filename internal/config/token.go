package config

import "time"

// TokenMaxLifetime caps signed proxy/newz tokens: tokens without exp, or expiring later than this from now, are rejected.
// Lower bound 12h because built-in stream links are issued for 12h.
var TokenMaxLifetime = mustParseDuration("STREMTHRU_TOKEN_MAX_LIFETIME", getEnv("STREMTHRU_TOKEN_MAX_LIFETIME"), 12*time.Hour)
