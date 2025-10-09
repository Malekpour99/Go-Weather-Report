package config

import "time"

var DefaultConfig = map[string]interface{}{
	"application.graceful_shutdown_timeout": 5 * time.Second, // 5 seconds
}
