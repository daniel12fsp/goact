package config

import (
	"errors"
	"fmt"

	"my_bar/internal/module"
)

var (
	ErrUndeclaredCapability = errors.New("module attempts to use undeclared capability")
)

type ModuleCapChecker interface {
	Name() string
	Capabilities() []module.Capability
}

func ValidateCapabilities(mod ModuleCapChecker) error {
	caps := mod.Capabilities()

	for _, cap := range caps {
		switch cap {
		case module.CapFilesystem, module.CapNetwork, module.CapIPC, module.CapExec:
		default:
			return fmt.Errorf("module %s declares unknown capability: %s", mod.Name(), cap)
		}
	}

	return nil
}

func CheckPermission(mod ModuleCapChecker, required module.Capability) error {
	caps := mod.Capabilities()

	for _, cap := range caps {
		if cap == required {
			return nil
		}
	}

	return fmt.Errorf("module %s lacks capability %s: %w", mod.Name(), required, ErrUndeclaredCapability)
}

func ValidateModulePermissions(mod ModuleCapChecker, allowedCaps []module.Capability) error {
	moduleCaps := mod.Capabilities()

	for _, modCap := range moduleCaps {
		found := false
		for _, allowedCap := range allowedCaps {
			if modCap == allowedCap {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("module %s requests capability %s not in allowed set", mod.Name(), modCap)
		}
	}

	return nil
}
