package policy

import (
	"fmt"
	"path/filepath"
	"strings"
)

func checkImagePolicy(p *Policy, cc ContainerCreate) []string {
	var reasons []string
	image := cc.Image

	// 1. Белый список образов
	if len(p.AllowedImages) > 0 {
		allowed := false
		for _, pattern := range p.AllowedImages {
			matched, err := filepath.Match(pattern, image)
			if err == nil && matched {
				allowed = true
				break
			}
		}
		if !allowed {
			reasons = append(reasons,
				fmt.Sprintf("image '%s' is not in allowed list", image))
		}
	}

	// 2. Запрет тега latest
	if p.ForbidLatestTag {
		tag := extractTag(image)
		if tag == "latest" || tag == "" { // "" = implicit latest
			reasons = append(reasons,
				"using ':latest' tag is forbidden (specify explicit version)")
		}
	}

	// 3. Проверка registry (белый список регистри)
	if len(p.AllowedRegistries) > 0 {
		registry := extractRegistry(image)
		allowed := false
		for _, allowedReg := range p.AllowedRegistries {
			if registry == allowedReg {
				allowed = true
				break
			}
		}
		if !allowed {
			reasons = append(reasons,
				fmt.Sprintf("registry '%s' is not allowed (image: %s)", registry, image))
		}
	}

	return reasons
}

// extractTag извлекает тег из имени образа
// "nginx:1.21" → "1.21"
// "nginx" → "" (implicit latest)
// "registry.local/myapp:v1.0" → "v1.0"
func extractTag(image string) string {
	// Убираем registry/hub часть (всё до первого / после registry)
	parts := strings.Split(image, "/")
	lastPart := parts[len(parts)-1]

	if strings.Contains(lastPart, "@") { // digest reference
		return ""
	}

	tagParts := strings.Split(lastPart, ":")
	if len(tagParts) < 2 {
		return ""
	}
	return tagParts[1]
}

// extractRegistry извлекает registry из имени образа
// "nginx" → "docker.io"
// "registry.local/myapp" → "registry.local"
// "docker.io/library/nginx" → "docker.io"
func extractRegistry(image string) string {
	if !strings.Contains(image, ".") && !strings.Contains(image, ":") {
		// Короткое имя без registry → Docker Hub
		return "docker.io"
	}

	parts := strings.Split(image, "/")
	if len(parts) == 1 {
		return "docker.io"
	}

	// Если первый компонент содержит точку или порт — это registry
	if strings.Contains(parts[0], ".") || strings.Contains(parts[0], ":") {
		return parts[0]
	}

	return "docker.io"
}
