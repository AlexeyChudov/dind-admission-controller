package policy

import (
	"fmt"
	"strconv"
	"strings"
)

func checkNetworkPolicy(p *Policy, cc ContainerCreate) []string {
	var reasons []string

	// 1. Запрещённые режимы сети
	networkMode := strings.ToLower(cc.HostConfig.NetworkMode)
	for _, forbidden := range p.ForbiddenNetworks {
		if networkMode == strings.ToLower(forbidden) {
			reasons = append(reasons,
				fmt.Sprintf("network mode '%s' is forbidden", networkMode))
		}
	}

	// 2. Host PID namespace
	if !p.AllowHostPid && strings.ToLower(cc.HostConfig.PidMode) == "host" {
		reasons = append(reasons,
			"host PID namespace is forbidden")
	}

	// 3. Запрещённые порты
	for portStr, bindings := range cc.HostConfig.PortBindings {
		port := extractPort(portStr)

		// Проверка на запрещённые порты
		for _, forbidden := range p.ForbiddenPorts {
			if port == forbidden {
				reasons = append(reasons,
					fmt.Sprintf("port %d is forbidden", port))
			}
		}

		// Проверка на разрешённые диапазоны
		if len(p.AllowedPortRanges) > 0 {
			allowed := false
			for _, r := range p.AllowedPortRanges {
				if port >= r.Start && port <= r.End {
					allowed = true
					break
				}
			}
			if !allowed {
				reasons = append(reasons,
					fmt.Sprintf("port %d is not in allowed ranges", port))
			}
		}

		// Проверка на публичный доступ (0.0.0.0)
		for _, binding := range bindings {
			if binding.HostIP == "0.0.0.0" || binding.HostIP == "::" {
				reasons = append(reasons,
					fmt.Sprintf("port %d: binding to all interfaces (0.0.0.0) is discouraged",
						port))
			}
		}
	}

	// 4. Проверка DNS (защита от переопределения)
	if len(cc.HostConfig.DNS) > 0 {
		reasons = append(reasons,
			"custom DNS servers are not allowed in production")
	}

	// 5. Проверка ExtraHosts (может использоваться для обхода DNS)
	if len(cc.HostConfig.ExtraHosts) > 0 {
		reasons = append(reasons,
			"custom host mappings (--add-host) are not allowed")
	}

	return reasons
}

// extractPort извлекает номер порта из строки вида "8080/tcp"
func extractPort(portProto string) int {
	parts := strings.Split(portProto, "/")
	if len(parts) == 0 {
		return 0
	}
	port, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0
	}
	return port
}
