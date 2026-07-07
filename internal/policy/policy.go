package policy

import (
	"encoding/json"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strings"
)

type Policy struct {
	DenyPrivileged  bool     `yaml:"deny_privileged"`
	ForbiddenMounts []string `yaml:"forbidden_mounts"`
	AllowedImages   []string `yaml:"allowed_images"` // пустой список – разрешено всё
}

func LoadPolicy(path string) (*Policy, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	p := &Policy{}
	if err := yaml.Unmarshal(data, p); err != nil {
		return nil, err
	}
	return p, nil
}

// ContainerCreate – поля, которые важны для проверки
type ContainerCreate struct {
	Image      string     `json:"Image"`
	HostConfig HostConfig `json:"HostConfig"`
}

type HostConfig struct {
	Privileged bool     `json:"Privileged"`
	Binds      []string `json:"Binds"`
}

// CheckContainerCreate возвращает причины отказа (пусто == OK)
func (p *Policy) CheckContainerCreate(body []byte) ([]string, error) {
	var cc ContainerCreate
	if err := json.Unmarshal(body, &cc); err != nil {
		return []string{"invalid JSON body"}, err
	}
	var reasons []string

	// 1. Привилегированный режим
	if p.DenyPrivileged && cc.HostConfig.Privileged {
		reasons = append(reasons, "privileged containers are forbidden")
	}

	// 2. Запрещённые монтирования
	for _, bind := range cc.HostConfig.Binds {
		hostPath := strings.Split(bind, ":")[0]
		for _, forbidden := range p.ForbiddenMounts {
			if strings.HasPrefix(hostPath, forbidden) {
				reasons = append(reasons, "mount of "+hostPath+" is forbidden")
			}
		}
	}

	// 3. Белый список образов
	if len(p.AllowedImages) > 0 {
		allowed := false
		for _, pattern := range p.AllowedImages {
			matched, err := filepath.Match(pattern, cc.Image)
			if err == nil && matched {
				allowed = true
				break
			}
		}
		if !allowed {
			reasons = append(reasons, "image "+cc.Image+" is not allowed")
		}
	}

	return reasons, nil
}
