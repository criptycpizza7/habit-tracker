package globalconfig

import "sync"

var globalConfigMap *map[string]any = nil
var configMutex sync.RWMutex

func SetGlobalConfigMap(config_map *map[string]any) {
	configMutex.Lock()
	defer configMutex.Unlock()
	globalConfigMap = config_map
}

func GlobalConfigMap() *map[string]any {
	configMutex.RLock()
	defer configMutex.RUnlock()
	return globalConfigMap
}
