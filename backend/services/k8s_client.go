package services

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"k8s-visualize/models"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type K8sClient struct {
	clientset *kubernetes.Clientset
}

func NewK8sClient(kubeconfigPath string) (*K8sClient, error) {
	absPath, err := filepath.Abs(kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %v", err)
	}

	config, err := clientcmd.BuildConfigFromFlags("", absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to build config: %v", err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create clientset: %v", err)
	}

	return &K8sClient{clientset: clientset}, nil
}

func (k *K8sClient) GetClusterTopology(ctx context.Context) (*models.ClusterTopology, error) {
	topology := &models.ClusterTopology{}

	// Get Nodes
	nodes, err := k.getNodes(ctx)
	if err != nil {
		return nil, err
	}
	topology.Nodes = nodes

	// Get Namespaces
	namespaces, err := k.getNamespaces(ctx)
	if err != nil {
		return nil, err
	}
	topology.Namespaces = namespaces

	// Get Pods
	pods, err := k.getPods(ctx)
	if err != nil {
		return nil, err
	}
	topology.Pods = pods

	// Get Deployments
	deployments, err := k.getDeployments(ctx)
	if err != nil {
		return nil, err
	}
	topology.Deployments = deployments

	// Get Services
	services, err := k.getServices(ctx)
	if err != nil {
		return nil, err
	}
	topology.Services = services

	// Get Ingresses
	ingresses, err := k.getIngresses(ctx)
	if err != nil {
		return nil, err
	}
	topology.Ingresses = ingresses

	// Get PVs
	pvs, err := k.getPVs(ctx)
	if err != nil {
		return nil, err
	}
	topology.PVs = pvs

	// Get PVCs
	pvcs, err := k.getPVCs(ctx)
	if err != nil {
		return nil, err
	}
	topology.PVCs = pvcs

	// Get ConfigMaps
	configMaps, err := k.getConfigMaps(ctx)
	if err != nil {
		return nil, err
	}
	topology.ConfigMaps = configMaps

	// Get Secrets
	secrets, err := k.getSecrets(ctx)
	if err != nil {
		return nil, err
	}
	topology.Secrets = secrets

	// Get StatefulSets
	statefulSets, err := k.getStatefulSets(ctx)
	if err != nil {
		return nil, err
	}
	topology.StatefulSets = statefulSets

	// Get DaemonSets
	daemonSets, err := k.getDaemonSets(ctx)
	if err != nil {
		return nil, err
	}
	topology.DaemonSets = daemonSets

	return topology, nil
}

func (k *K8sClient) getNodes(ctx context.Context) ([]models.Node, error) {
	nodeList, err := k.clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var nodes []models.Node
	for _, n := range nodeList.Items {
		node := models.Node{
			Name:    n.Name,
			Labels:  n.Labels,
			PodCIDR: n.Spec.PodCIDR,
		}

		// Determine role
		if _, ok := n.Labels["node-role.kubernetes.io/control-plane"]; ok {
			node.Role = "control-plane"
		} else if _, ok := n.Labels["node-role.kubernetes.io/master"]; ok {
			node.Role = "master"
		} else {
			node.Role = "worker"
		}

		// Get status
		for _, cond := range n.Status.Conditions {
			if cond.Type == v1.NodeReady {
				if cond.Status == v1.ConditionTrue {
					node.Status = "Ready"
				} else {
					node.Status = "NotReady"
				}
			}
		}

		// Get resources
		node.CPU = n.Status.Capacity.Cpu().String()
		node.Memory = n.Status.Capacity.Memory().String()

		// Get internal IP
		for _, addr := range n.Status.Addresses {
			if addr.Type == v1.NodeInternalIP {
				node.InternalIP = addr.Address
			}
		}

		nodes = append(nodes, node)
	}
	return nodes, nil
}

func (k *K8sClient) getNamespaces(ctx context.Context) ([]models.Namespace, error) {
	nsList, err := k.clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var namespaces []models.Namespace
	for _, ns := range nsList.Items {
		namespaces = append(namespaces, models.Namespace{
			Name:   ns.Name,
			Status: string(ns.Status.Phase),
		})
	}
	return namespaces, nil
}

func (k *K8sClient) getPods(ctx context.Context) ([]models.Pod, error) {
	podList, err := k.clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var pods []models.Pod
	for _, p := range podList.Items {
		pod := models.Pod{
			Name:      p.Name,
			Namespace: p.Namespace,
			Status:    string(p.Status.Phase),
			NodeName:  p.Spec.NodeName,
			PodIP:     p.Status.PodIP,
			Labels:    p.Labels,
		}
		if len(p.OwnerReferences) > 0 {
			pod.OwnerKind = p.OwnerReferences[0].Kind
			pod.OwnerName = p.OwnerReferences[0].Name
		}
		pods = append(pods, pod)
	}
	return pods, nil
}

func (k *K8sClient) getDeployments(ctx context.Context) ([]models.Deployment, error) {
	depList, err := k.clientset.AppsV1().Deployments("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var deployments []models.Deployment
	for _, d := range depList.Items {
		replicas := int32(1)
		if d.Spec.Replicas != nil {
			replicas = *d.Spec.Replicas
		}
		deployments = append(deployments, models.Deployment{
			Name:        d.Name,
			Namespace:   d.Namespace,
			Replicas:    replicas,
			Ready:       d.Status.ReadyReplicas,
			MatchLabels: d.Spec.Selector.MatchLabels,
		})
	}
	return deployments, nil
}

func (k *K8sClient) getServices(ctx context.Context) ([]models.Service, error) {
	svcList, err := k.clientset.CoreV1().Services("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var services []models.Service
	for _, s := range svcList.Items {
		var ports []string
		for _, p := range s.Spec.Ports {
			ports = append(ports, fmt.Sprintf("%d/%s", p.Port, p.Protocol))
		}
		services = append(services, models.Service{
			Name:      s.Name,
			Namespace: s.Namespace,
			Type:      string(s.Spec.Type),
			ClusterIP: s.Spec.ClusterIP,
			Ports:     ports,
			Selector:  s.Spec.Selector,
		})
	}
	return services, nil
}

func (k *K8sClient) getIngresses(ctx context.Context) ([]models.Ingress, error) {
	ingList, err := k.clientset.NetworkingV1().Ingresses("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var ingresses []models.Ingress
	for _, i := range ingList.Items {
		var hosts []string
		var backends []models.IngressBackend
		for _, rule := range i.Spec.Rules {
			hosts = append(hosts, rule.Host)
			if rule.HTTP != nil {
				for _, path := range rule.HTTP.Paths {
					if path.Backend.Service != nil {
						port := ""
						if path.Backend.Service.Port.Number != 0 {
							port = fmt.Sprintf("%d", path.Backend.Service.Port.Number)
						} else {
							port = path.Backend.Service.Port.Name
						}
						backends = append(backends, models.IngressBackend{
							ServiceName: path.Backend.Service.Name,
							ServicePort: port,
							Path:        path.Path,
						})
					}
				}
			}
		}
		// Also check default backend
		if i.Spec.DefaultBackend != nil && i.Spec.DefaultBackend.Service != nil {
			port := ""
			if i.Spec.DefaultBackend.Service.Port.Number != 0 {
				port = fmt.Sprintf("%d", i.Spec.DefaultBackend.Service.Port.Number)
			} else {
				port = i.Spec.DefaultBackend.Service.Port.Name
			}
			backends = append(backends, models.IngressBackend{
				ServiceName: i.Spec.DefaultBackend.Service.Name,
				ServicePort: port,
				Path:        "/",
			})
		}
		ingresses = append(ingresses, models.Ingress{
			Name:      i.Name,
			Namespace: i.Namespace,
			Hosts:     hosts,
			Backends:  backends,
		})
	}
	return ingresses, nil
}

func (k *K8sClient) getPVs(ctx context.Context) ([]models.PV, error) {
	pvList, err := k.clientset.CoreV1().PersistentVolumes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var pvs []models.PV
	for _, pv := range pvList.Items {
		var accessModes []string
		for _, am := range pv.Spec.AccessModes {
			accessModes = append(accessModes, string(am))
		}
		pvs = append(pvs, models.PV{
			Name:         pv.Name,
			Capacity:     pv.Spec.Capacity.Storage().String(),
			AccessModes:  accessModes,
			Status:       string(pv.Status.Phase),
			StorageClass: pv.Spec.StorageClassName,
		})
	}
	return pvs, nil
}

func (k *K8sClient) getPVCs(ctx context.Context) ([]models.PVC, error) {
	pvcList, err := k.clientset.CoreV1().PersistentVolumeClaims("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var pvcs []models.PVC
	for _, pvc := range pvcList.Items {
		storageClass := ""
		if pvc.Spec.StorageClassName != nil {
			storageClass = *pvc.Spec.StorageClassName
		}
		capacity := ""
		if pvc.Status.Capacity != nil {
			capacity = pvc.Status.Capacity.Storage().String()
		}
		pvcs = append(pvcs, models.PVC{
			Name:         pvc.Name,
			Namespace:    pvc.Namespace,
			Status:       string(pvc.Status.Phase),
			Volume:       pvc.Spec.VolumeName,
			Capacity:     capacity,
			StorageClass: storageClass,
		})
	}
	return pvcs, nil
}

func (k *K8sClient) getConfigMaps(ctx context.Context) ([]models.ConfigMap, error) {
	cmList, err := k.clientset.CoreV1().ConfigMaps("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var configMaps []models.ConfigMap
	for _, cm := range cmList.Items {
		configMaps = append(configMaps, models.ConfigMap{
			Name:      cm.Name,
			Namespace: cm.Namespace,
			DataCount: len(cm.Data),
		})
	}
	return configMaps, nil
}

func (k *K8sClient) getSecrets(ctx context.Context) ([]models.Secret, error) {
	secretList, err := k.clientset.CoreV1().Secrets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var secrets []models.Secret
	for _, s := range secretList.Items {
		secrets = append(secrets, models.Secret{
			Name:      s.Name,
			Namespace: s.Namespace,
			Type:      string(s.Type),
			DataCount: len(s.Data),
		})
	}
	return secrets, nil
}

func (k *K8sClient) getStatefulSets(ctx context.Context) ([]models.StatefulSet, error) {
	ssList, err := k.clientset.AppsV1().StatefulSets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var statefulSets []models.StatefulSet
	for _, ss := range ssList.Items {
		statefulSets = append(statefulSets, models.StatefulSet{
			Name:      ss.Name,
			Namespace: ss.Namespace,
			Replicas:  *ss.Spec.Replicas,
			Ready:     ss.Status.ReadyReplicas,
		})
	}
	return statefulSets, nil
}

func (k *K8sClient) getDaemonSets(ctx context.Context) ([]models.DaemonSet, error) {
	dsList, err := k.clientset.AppsV1().DaemonSets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var daemonSets []models.DaemonSet
	for _, ds := range dsList.Items {
		daemonSets = append(daemonSets, models.DaemonSet{
			Name:      ds.Name,
			Namespace: ds.Namespace,
			Desired:   ds.Status.DesiredNumberScheduled,
			Ready:     ds.Status.NumberReady,
		})
	}
	return daemonSets, nil
}

// GetResourceDetail returns detailed information about a specific resource
func (k *K8sClient) GetResourceDetail(ctx context.Context, resourceType, namespace, name string) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	switch resourceType {
	case "k8sNode", "node":
		node, err := k.clientset.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		result["kind"] = "Node"
		result["name"] = node.Name
		result["labels"] = node.Labels
		result["annotations"] = node.Annotations
		result["creationTimestamp"] = node.CreationTimestamp
		result["status"] = map[string]interface{}{
			"conditions":  node.Status.Conditions,
			"addresses":   node.Status.Addresses,
			"capacity":    node.Status.Capacity,
			"allocatable": node.Status.Allocatable,
			"nodeInfo":    node.Status.NodeInfo,
		}
		result["spec"] = map[string]interface{}{
			"podCIDR":       node.Spec.PodCIDR,
			"providerID":    node.Spec.ProviderID,
			"unschedulable": node.Spec.Unschedulable,
			"taints":        node.Spec.Taints,
		}

	case "namespace":
		ns, err := k.clientset.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		result["kind"] = "Namespace"
		result["name"] = ns.Name
		result["labels"] = ns.Labels
		result["annotations"] = ns.Annotations
		result["creationTimestamp"] = ns.CreationTimestamp
		result["status"] = map[string]interface{}{
			"phase": ns.Status.Phase,
		}

	case "deployment":
		deploy, err := k.clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		result["kind"] = "Deployment"
		result["name"] = deploy.Name
		result["namespace"] = deploy.Namespace
		result["labels"] = deploy.Labels
		result["annotations"] = deploy.Annotations
		result["creationTimestamp"] = deploy.CreationTimestamp
		result["spec"] = map[string]interface{}{
			"replicas": deploy.Spec.Replicas,
			"selector": deploy.Spec.Selector,
			"strategy": deploy.Spec.Strategy,
			"template": map[string]interface{}{
				"labels":     deploy.Spec.Template.Labels,
				"containers": getContainerSpecs(deploy.Spec.Template.Spec.Containers),
			},
		}
		result["status"] = map[string]interface{}{
			"replicas":            deploy.Status.Replicas,
			"readyReplicas":       deploy.Status.ReadyReplicas,
			"availableReplicas":   deploy.Status.AvailableReplicas,
			"unavailableReplicas": deploy.Status.UnavailableReplicas,
			"conditions":          deploy.Status.Conditions,
		}

	case "service":
		svc, err := k.clientset.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		result["kind"] = "Service"
		result["name"] = svc.Name
		result["namespace"] = svc.Namespace
		result["labels"] = svc.Labels
		result["annotations"] = svc.Annotations
		result["creationTimestamp"] = svc.CreationTimestamp
		result["spec"] = map[string]interface{}{
			"type":            svc.Spec.Type,
			"clusterIP":       svc.Spec.ClusterIP,
			"externalIPs":     svc.Spec.ExternalIPs,
			"ports":           svc.Spec.Ports,
			"selector":        svc.Spec.Selector,
			"sessionAffinity": svc.Spec.SessionAffinity,
		}

	case "ingress":
		ing, err := k.clientset.NetworkingV1().Ingresses(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		result["kind"] = "Ingress"
		result["name"] = ing.Name
		result["namespace"] = ing.Namespace
		result["labels"] = ing.Labels
		result["annotations"] = ing.Annotations
		result["creationTimestamp"] = ing.CreationTimestamp
		result["spec"] = map[string]interface{}{
			"ingressClassName": ing.Spec.IngressClassName,
			"rules":            ing.Spec.Rules,
			"tls":              ing.Spec.TLS,
		}
		result["status"] = ing.Status

	case "configmap":
		cm, err := k.clientset.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		result["kind"] = "ConfigMap"
		result["name"] = cm.Name
		result["namespace"] = cm.Namespace
		result["labels"] = cm.Labels
		result["annotations"] = cm.Annotations
		result["creationTimestamp"] = cm.CreationTimestamp
		result["data"] = cm.Data
		result["binaryData"] = formatBinaryData(cm.BinaryData)

	case "secret":
		sec, err := k.clientset.CoreV1().Secrets(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		result["kind"] = "Secret"
		result["name"] = sec.Name
		result["namespace"] = sec.Namespace
		result["labels"] = sec.Labels
		result["annotations"] = sec.Annotations
		result["creationTimestamp"] = sec.CreationTimestamp
		result["type"] = sec.Type
		// Don't expose actual secret data, just keys
		dataKeys := make([]string, 0, len(sec.Data))
		for k := range sec.Data {
			dataKeys = append(dataKeys, k)
		}
		result["dataKeys"] = dataKeys

	case "pvc":
		pvc, err := k.clientset.CoreV1().PersistentVolumeClaims(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		result["kind"] = "PersistentVolumeClaim"
		result["name"] = pvc.Name
		result["namespace"] = pvc.Namespace
		result["labels"] = pvc.Labels
		result["annotations"] = pvc.Annotations
		result["creationTimestamp"] = pvc.CreationTimestamp
		result["spec"] = map[string]interface{}{
			"accessModes":      pvc.Spec.AccessModes,
			"resources":        pvc.Spec.Resources,
			"storageClassName": pvc.Spec.StorageClassName,
			"volumeMode":       pvc.Spec.VolumeMode,
			"volumeName":       pvc.Spec.VolumeName,
		}
		result["status"] = map[string]interface{}{
			"phase":       pvc.Status.Phase,
			"capacity":    pvc.Status.Capacity,
			"accessModes": pvc.Status.AccessModes,
		}

	case "pv":
		pv, err := k.clientset.CoreV1().PersistentVolumes().Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		result["kind"] = "PersistentVolume"
		result["name"] = pv.Name
		result["labels"] = pv.Labels
		result["annotations"] = pv.Annotations
		result["creationTimestamp"] = pv.CreationTimestamp
		result["spec"] = map[string]interface{}{
			"capacity":                      pv.Spec.Capacity,
			"accessModes":                   pv.Spec.AccessModes,
			"persistentVolumeReclaimPolicy": pv.Spec.PersistentVolumeReclaimPolicy,
			"storageClassName":              pv.Spec.StorageClassName,
			"volumeMode":                    pv.Spec.VolumeMode,
			"claimRef":                      pv.Spec.ClaimRef,
		}
		result["status"] = map[string]interface{}{
			"phase":   pv.Status.Phase,
			"message": pv.Status.Message,
			"reason":  pv.Status.Reason,
		}

	default:
		return nil, fmt.Errorf("unsupported resource type: %s", resourceType)
	}

	return result, nil
}

// Helper to get container specs
func getContainerSpecs(containers []v1.Container) []map[string]interface{} {
	result := make([]map[string]interface{}, len(containers))
	for i, c := range containers {
		result[i] = map[string]interface{}{
			"name":      c.Name,
			"image":     c.Image,
			"ports":     c.Ports,
			"env":       c.Env,
			"resources": c.Resources,
			"command":   c.Command,
			"args":      c.Args,
		}
	}
	return result
}

// Helper to format binary data (just show keys and sizes)
func formatBinaryData(data map[string][]byte) map[string]string {
	result := make(map[string]string)
	for k, v := range data {
		result[k] = fmt.Sprintf("[%d bytes]", len(v))
	}
	return result
}

// GetEvents returns cluster events
func (k *K8sClient) GetEvents(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	eventList, err := k.clientset.CoreV1().Events("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	// Sort events by last timestamp (newest first)
	events := eventList.Items
	for i := 0; i < len(events)-1; i++ {
		for j := i + 1; j < len(events); j++ {
			timeI := events[i].LastTimestamp.Time
			timeJ := events[j].LastTimestamp.Time
			if timeI.IsZero() {
				timeI = events[i].EventTime.Time
			}
			if timeJ.IsZero() {
				timeJ = events[j].EventTime.Time
			}
			if timeJ.After(timeI) {
				events[i], events[j] = events[j], events[i]
			}
		}
	}

	// Limit results
	if limit > 0 && len(events) > limit {
		events = events[:limit]
	}

	result := make([]map[string]interface{}, len(events))
	for i, event := range events {
		lastTime := event.LastTimestamp.Time
		if lastTime.IsZero() {
			lastTime = event.EventTime.Time
		}
		if lastTime.IsZero() {
			lastTime = event.CreationTimestamp.Time
		}

		result[i] = map[string]interface{}{
			"name":      event.Name,
			"namespace": event.Namespace,
			"type":      event.Type,
			"reason":    event.Reason,
			"message":   event.Message,
			"count":     event.Count,
			"lastTime":  lastTime,
			"object": map[string]string{
				"kind": event.InvolvedObject.Kind,
				"name": event.InvolvedObject.Name,
			},
			"source": event.Source.Component,
		}
	}

	return result, nil
}

// Helper function - used in imports
var _ = strings.Contains
