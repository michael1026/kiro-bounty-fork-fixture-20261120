package victim

import dep "github.com/michael1026/kiro-go-dep-upstream-20261211"

// DependencyHealth exercises the owned direct dependency through a normal API.
func DependencyHealth() string {
	return dep.Health()
}
