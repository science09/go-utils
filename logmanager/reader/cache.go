package logs

import (
	"fmt"
	"path"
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

func (self *Manager) getCacheKey() string {
	return path.Join(self.cachePrefix, self.getIndexFilepath())
}

func (self *Manager) tryUpdateCache(res []string, no int) {
	if self.cache == nil {
		return
	}

	key := self.getCacheKey()

}
