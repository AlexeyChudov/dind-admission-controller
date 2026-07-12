package policy

import (
	"fmt"
	"strings"
)

func checkSecurityPolicy(p *Policy, cc ContainerCreate) []string {
	var reasons []string

	// 1. Привилегированный режим
	if p.DenyPrivileged && cc.HostConfig.Privileged {
		reasons = append(reasons,
			"privileged mode is forbidden (security policy)")
	}

	// 2. Запрещённые capabilities
	forbiddenCaps := map[string]bool{}
	for _, cap := range p.ForbiddenCapabilities {
		forbiddenCaps[strings.ToUpper(cap)] = true
	}

	for _, cap := range cc.HostConfig.CapAdd {
		if forbiddenCaps[strings.ToUpper(cap)] {
			reasons = append(reasons,
				fmt.Sprintf("capability %s is forbidden", cap))
		}
	}

	// 3. Обязательный сброс capabilities
	// Проверяем, что ВСЕ указанные в require_cap_drop присутствуют в CapDrop
	if len(p.RequireCapDrop) > 0 {
		dropped := map[string]bool{}
		for _, cap := range cc.HostConfig.CapDrop {
			dropped[strings.ToUpper(cap)] = true
		}
		for _, req := range p.RequireCapDrop {
			if !dropped[strings.ToUpper(req)] {
				reasons = append(reasons,
					fmt.Sprintf("capability %s must be dropped (security policy)", req))
			}
		}
	}

	// 4. Запрещённые bind mounts
	for _, bind := range cc.HostConfig.Binds {
		hostPath := strings.Split(bind, ":")[0]
		for _, forbidden := range p.ForbiddenBindMounts {
			if strings.HasPrefix(hostPath, forbidden) {
				reasons = append(reasons,
					fmt.Sprintf("bind mount '%s' is forbidden (matches forbidden path %s)",
						hostPath, forbidden))
			}
		}
	}

	// 5. Read-only файловая система
	if p.ForceReadOnly && !cc.HostConfig.ReadonlyRootfs {
		reasons = append(reasons,
			"read-only root filesystem is required")
	}

	// 6. Обязательные security options
	if len(p.RequireSecurityOpt) > 0 {
		opts := map[string]bool{}
		for _, opt := range cc.HostConfig.SecurityOpt {
			// нормализуем: удаляем пробелы, приводим к нижнему регистру
			normalized := strings.ToLower(strings.TrimSpace(opt))
			opts[normalized] = true
		}
		for _, req := range p.RequireSecurityOpt {
			normalized := strings.ToLower(strings.TrimSpace(req))
			if !opts[normalized] {
				reasons = append(reasons,
					fmt.Sprintf("security option '%s' is required", req))
			}
		}
	}

	// 7. Проверка на монтирование Docker socket (дополнительная проверка)
	for _, bind := range cc.HostConfig.Binds {
		if strings.Contains(bind, "docker.sock") {
			reasons = append(reasons,
				"mounting Docker socket is strictly forbidden")
		}
	}

	return reasons
}
