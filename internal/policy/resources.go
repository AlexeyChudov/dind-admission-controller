package policy

import (
	"fmt"
)

const (
	megabyte = 1024 * 1024
	microCPU = 100000 // 0.1 CPU = 100000 микросекунд
)

func checkResourcePolicy(p *Policy, cc ContainerCreate) []string {
	var reasons []string
	limits := p.ResourceLimits

	// 1. Ограничения памяти
	if limits.MemoryMinMB > 0 {
		minBytes := limits.MemoryMinMB * megabyte
		if cc.HostConfig.Memory > 0 && cc.HostConfig.Memory < minBytes {
			reasons = append(reasons,
				fmt.Sprintf("memory limit %dMB is below minimum %dMB",
					cc.HostConfig.Memory/megabyte, limits.MemoryMinMB))
		}
		// Если память не указана вообще
		if cc.HostConfig.Memory == 0 {
			reasons = append(reasons,
				"memory limit must be explicitly set")
		}
	}

	if limits.MemoryMaxMB > 0 {
		maxBytes := limits.MemoryMaxMB * megabyte
		if cc.HostConfig.Memory > maxBytes {
			reasons = append(reasons,
				fmt.Sprintf("memory limit %dMB exceeds maximum %dMB",
					cc.HostConfig.Memory/megabyte, limits.MemoryMaxMB))
		}
	}

	// 2. Ограничения CPU
	cpuLimit := cc.HostConfig.CPUQuota // в микросекундах на период
	if cpuLimit == 0 {
		cpuLimit = cc.HostConfig.NanoCPUs / 1000 // NanoCPUs → микросекунды
	}

	if limits.CPUQuotaMin > 0 && cpuLimit > 0 && cpuLimit < limits.CPUQuotaMin {
		reasons = append(reasons,
			fmt.Sprintf("CPU quota %.2f is below minimum %.2f",
				float64(cpuLimit)/microCPU, float64(limits.CPUQuotaMin)/microCPU))
	}
	if limits.CPUQuotaMax > 0 && cpuLimit > limits.CPUQuotaMax {
		reasons = append(reasons,
			fmt.Sprintf("CPU quota %.2f exceeds maximum %.2f",
				float64(cpuLimit)/microCPU, float64(limits.CPUQuotaMax)/microCPU))
	}

	// 3. Ограничение количества процессов
	if limits.PidsMax > 0 {
		if cc.HostConfig.PidsLimit > limits.PidsMax {
			reasons = append(reasons,
				fmt.Sprintf("PID limit %d exceeds maximum %d",
					cc.HostConfig.PidsLimit, limits.PidsMax))
		}
		if cc.HostConfig.PidsLimit == 0 {
			reasons = append(reasons,
				"PID limit must be set")
		}
	}

	// 4. Запрет на изменение ulimits
	if p.ForbidUlimitsOverride && len(cc.HostConfig.Ulimits) > 0 {
		reasons = append(reasons,
			"custom ulimits are not allowed (policy: forbid_ulimits_override)")
	}

	return reasons
}
