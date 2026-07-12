package policy

import (
	"encoding/json"
	"sync"
)

// PolicyRule — одна проверка (возвращает причины отказа)
type PolicyRule func(container ContainerCreate) []string

// ContainerCreate — полная структура запроса на создание контейнера
// (ключевые поля, которые проверяем)
type ContainerCreate struct {
	Image      string `json:"Image"`
	Hostname   string `json:"Hostname,omitempty"`
	Domainname string `json:"Domainname,omitempty"`
	User       string `json:"User,omitempty"`

	// Параметры хоста
	HostConfig HostConfig `json:"HostConfig,omitempty"`

	// Настройки сети
	NetworkingConfig *NetworkingConfig `json:"NetworkingConfig,omitempty"`

	// Labels (метаданные)
	Labels map[string]string `json:"Labels,omitempty"`
}

// HostConfig — конфигурация контейнера на хосте
type HostConfig struct {
	Privileged     bool                     `json:"Privileged,omitempty"`
	CapAdd         []string                 `json:"CapAdd,omitempty"`
	CapDrop        []string                 `json:"CapDrop,omitempty"`
	Binds          []string                 `json:"Binds,omitempty"`
	NetworkMode    string                   `json:"NetworkMode,omitempty"`
	PidMode        string                   `json:"PidMode,omitempty"`
	ReadonlyRootfs bool                     `json:"ReadonlyRootfs,omitempty"`
	SecurityOpt    []string                 `json:"SecurityOpt,omitempty"`
	Memory         int64                    `json:"Memory,omitempty"` // байты
	MemorySwap     int64                    `json:"MemorySwap,omitempty"`
	CPUPeriod      int64                    `json:"CpuPeriod,omitempty"`
	CPUQuota       int64                    `json:"CpuQuota,omitempty"`
	NanoCPUs       int64                    `json:"NanoCpus,omitempty"` // 1e9 = 1 CPU
	PidsLimit      int64                    `json:"PidsLimit,omitempty"`
	PortBindings   map[string][]PortBinding `json:"PortBindings,omitempty"`
	DNS            []string                 `json:"Dns,omitempty"`
	DNSOptions     []string                 `json:"DnsOptions,omitempty"`
	DNSSearch      []string                 `json:"DnsSearch,omitempty"`
	ExtraHosts     []string                 `json:"ExtraHosts,omitempty"`
	Ulimits        []Ulimit                 `json:"Ulimits,omitempty"`
	Tmpfs          map[string]string        `json:"Tmpfs,omitempty"`
}

// NetworkingConfig — сетевые настройки
type NetworkingConfig struct {
	EndpointsConfig map[string]*EndpointSettings `json:"EndpointsConfig,omitempty"`
}

// EndpointSettings — настройки конечной точки сети
type EndpointSettings struct {
	IPAMConfig *EndpointIPAMConfig `json:"IPAMConfig,omitempty"`
}

// EndpointIPAMConfig — настройки IPAM
type EndpointIPAMConfig struct {
	IPv4Address string `json:"IPv4Address,omitempty"`
	IPv6Address string `json:"IPv6Address,omitempty"`
}

// PortBinding — проброс порта
type PortBinding struct {
	HostIP   string `json:"HostIp,omitempty"`
	HostPort string `json:"HostPort,omitempty"`
}

// Ulimit — ограничение ресурсов
type Ulimit struct {
	Name string `json:"Name"`
	Hard int64  `json:"Hard"`
	Soft int64  `json:"Soft"`
}

// Policy — структура конфигурации политик
type Policy struct {
	mu sync.RWMutex `yaml:"-"` // для потокобезопасного доступа

	// Безопасность
	DenyPrivileged        bool     `yaml:"deny_privileged"`
	ForbiddenCapabilities []string `yaml:"forbidden_capabilities"`
	RequireCapDrop        []string `yaml:"require_cap_drop"`
	ForbiddenBindMounts   []string `yaml:"forbidden_bind_mounts"`
	ForceReadOnly         bool     `yaml:"force_read_only"`
	RequireSecurityOpt    []string `yaml:"require_security_opt"`

	// Ресурсы
	ResourceLimits        ResourceLimits `yaml:"resource_limits"`
	ForbidUlimitsOverride bool           `yaml:"forbid_ulimits_override"`

	// Сеть
	ForbiddenNetworks []string    `yaml:"forbidden_networks"`
	AllowHostPid      bool        `yaml:"allow_host_pid"`
	ForbiddenPorts    []int       `yaml:"forbidden_ports"`
	AllowedPortRanges []PortRange `yaml:"allowed_port_ranges"`

	// Образы
	AllowedImages     []string `yaml:"allowed_images"`
	ForbidLatestTag   bool     `yaml:"forbid_latest_tag"`
	AllowedRegistries []string `yaml:"allowed_registries"`

	// Метаданные
	RequiredLabels     []string `yaml:"required_labels"`
	ForbidLabelRemoval []string `yaml:"forbid_label_removal"`
}

// ResourceLimits — лимиты ресурсов
type ResourceLimits struct {
	MemoryMinMB int64 `yaml:"memory_min_mb"`
	MemoryMaxMB int64 `yaml:"memory_max_mb"`
	CPUQuotaMin int64 `yaml:"cpu_quota_min"` // в микросекундах (100000 = 0.1 CPU)
	CPUQuotaMax int64 `yaml:"cpu_quota_max"`
	PidsMax     int64 `yaml:"pids_max"`
}

// PortRange — диапазон портов
type PortRange struct {
	Start int `yaml:"start"`
	End   int `yaml:"end"`
}

// ParseBody парсит тело запроса в структуру ContainerCreate
func ParseBody(body []byte) (*ContainerCreate, error) {
	var cc ContainerCreate
	if err := json.Unmarshal(body, &cc); err != nil {
		return nil, err
	}
	return &cc, nil
}

// CheckContainerCreate — главный метод проверки ВСЕХ политик
func (p *Policy) CheckContainerCreate(body []byte) ([]string, error) {
	cc, err := ParseBody(body)
	if err != nil {
		return []string{"invalid JSON body"}, err
	}

	var violations []string

	// Последовательно проверяем все группы политик
	violations = append(violations, checkSecurityPolicy(p, *cc)...)
	violations = append(violations, checkResourcePolicy(p, *cc)...)
	violations = append(violations, checkNetworkPolicy(p, *cc)...)
	violations = append(violations, checkImagePolicy(p, *cc)...)
	violations = append(violations, checkMetadataPolicy(p, *cc)...)

	return violations, nil
}
