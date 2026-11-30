package metamodel

import "sync"

var (
	registryMu sync.RWMutex
	classes    = make(map[string]*ClassDesc)
)

// RegisterClassDesc registers a class descriptor in the global catalog
func RegisterClassDesc(cls *ClassDesc) {
	if cls == nil || cls.Name == "" {
		return
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	classes[cls.Name] = cls
}

// LookupClassDesc looks up a class descriptor by its fully qualified name
func LookupClassDesc(name string) (*ClassDesc, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	cls, found := classes[name]
	return cls, found
}
