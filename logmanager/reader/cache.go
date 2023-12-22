package logs

import (
	"fmt"
	"time"
)

type Cacher interface {
	Set(k string, x interface{}, d time.Duration)
	Get(k string) (interface{}, bool)
}

func getCacheKey(prefix string, identifier string) string {
	if len(prefix) == 0 {
		return identifier
	}
	return fmt.Sprintf("%s_%s", prefix, identifier)
}
