package models

// ClusterTopology represents the entire cluster topology
type ClusterTopology struct {
	Nodes        []Node        `json:"nodes"`
	Namespaces   []Namespace   `json:"namespaces"`
	Pods         []Pod         `json:"pods"`
	Deployments  []Deployment  `json:"deployments"`
	Services     []Service     `json:"services"`
	Ingresses    []Ingress     `json:"ingresses"`
	PVs          []PV          `json:"pvs"`
	PVCs         []PVC         `json:"pvcs"`
	ConfigMaps   []ConfigMap   `json:"configMaps"`
	Secrets      []Secret      `json:"secrets"`
	StatefulSets []StatefulSet `json:"statefulSets"`
	DaemonSets   []DaemonSet   `json:"daemonSets"`
}

// Node represents a Kubernetes node
type Node struct {
	Name       string            `json:"name"`
	Status     string            `json:"status"`
	Role       string            `json:"role"`
	Labels     map[string]string `json:"labels"`
	CPU        string            `json:"cpu"`
	Memory     string            `json:"memory"`
	PodCIDR    string            `json:"podCIDR"`
	InternalIP string            `json:"internalIP"`
}

// Namespace represents a Kubernetes namespace
type Namespace struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// Pod represents a Kubernetes pod
type Pod struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Status    string            `json:"status"`
	NodeName  string            `json:"nodeName"`
	PodIP     string            `json:"podIP"`
	OwnerKind string            `json:"ownerKind"`
	OwnerName string            `json:"ownerName"`
	Labels    map[string]string `json:"labels"`
}

// Deployment represents a Kubernetes deployment
type Deployment struct {
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace"`
	Replicas    int32             `json:"replicas"`
	Ready       int32             `json:"ready"`
	MatchLabels map[string]string `json:"matchLabels"`
}

// Service represents a Kubernetes service
type Service struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Type      string            `json:"type"`
	ClusterIP string            `json:"clusterIP"`
	Ports     []string          `json:"ports"`
	Selector  map[string]string `json:"selector"`
}

// IngressBackend represents a backend service for an ingress rule
type IngressBackend struct {
	ServiceName string `json:"serviceName"`
	ServicePort string `json:"servicePort"`
	Path        string `json:"path"`
}

// Ingress represents a Kubernetes ingress
type Ingress struct {
	Name      string           `json:"name"`
	Namespace string           `json:"namespace"`
	Hosts     []string         `json:"hosts"`
	Backends  []IngressBackend `json:"backends"`
}

// PV represents a PersistentVolume
type PV struct {
	Name         string   `json:"name"`
	Capacity     string   `json:"capacity"`
	AccessModes  []string `json:"accessModes"`
	Status       string   `json:"status"`
	StorageClass string   `json:"storageClass"`
}

// PVC represents a PersistentVolumeClaim
type PVC struct {
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	Status       string `json:"status"`
	Volume       string `json:"volume"`
	Capacity     string `json:"capacity"`
	StorageClass string `json:"storageClass"`
}

// ConfigMap represents a Kubernetes ConfigMap
type ConfigMap struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	DataCount int    `json:"dataCount"`
}

// Secret represents a Kubernetes Secret
type Secret struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Type      string `json:"type"`
	DataCount int    `json:"dataCount"`
}

// StatefulSet represents a Kubernetes StatefulSet
type StatefulSet struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Replicas  int32  `json:"replicas"`
	Ready     int32  `json:"ready"`
}

// DaemonSet represents a Kubernetes DaemonSet
type DaemonSet struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Desired   int32  `json:"desired"`
	Ready     int32  `json:"ready"`
}
