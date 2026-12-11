package victim

import dep "github.com/bugbounty10261/kiro-go-dep-upstream-20261211"

// DependencyHealth exercises the owned direct dependency through a normal API.
func DependencyHealth() string {
	return dep.Health()
}
