package routers

import "testing"

func TestNewModuleHandlersKeepsAuthenticationModulesDisabled(t *testing.T) {
	moduleHandlers, err := newModuleHandlers(ModuleDependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if moduleHandlers.Catalog == nil {
		t.Fatal("catalog handler was not constructed")
	}
	if moduleHandlers.Auth != nil || moduleHandlers.Learning != nil {
		t.Fatal("authentication-dependent handlers were constructed while authentication is disabled")
	}
}
