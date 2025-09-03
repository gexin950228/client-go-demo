package kubernetes_utils

import (
	"fmt"
	"strings"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/model"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

// buildServerConfigs parses address strings like "127.0.0.1:8848" into nacos server configs
func buildServerConfigs(serverAddrs []string) []constant.ServerConfig {
	var servers []constant.ServerConfig
	for _, addr := range serverAddrs {
		addr = strings.TrimSpace(addr)
		if addr == "" {
			continue
		}
		parts := strings.Split(addr, ":")
		host := parts[0]
		port := uint64(8848)
		if len(parts) == 2 {
			// best-effort parse
			if p, err := fmt.Sscanf(parts[1], "%d", &port); err != nil || p == 0 {
				port = 8848
			}
		}
		servers = append(servers, constant.ServerConfig{IpAddr: host, Port: port})
	}
	return servers
}

// GetAllServiceInstances returns all registered instances for a service (healthy and unhealthy)
func GetAllServiceInstances(serverAddrs []string, namespaceId, serviceName, groupName string) ([]model.Instance, error) {
	serverConfigs := buildServerConfigs(serverAddrs)
	clientConfig := constant.ClientConfig{
		NamespaceId:         namespaceId,
		TimeoutMs:           5000,
		BeatInterval:        5000,
		NotLoadCacheAtStart: true,
		LogLevel:            "info",
	}

	cli, err := clients.NewNamingClient(
		vo.NacosClientParam{
			ClientConfig:  &clientConfig,
			ServerConfigs: serverConfigs,
		},
	)
	if err != nil {
		return nil, err
	}

	// Use GetService to fetch all instances (includes healthy/unhealthy and enabled/disabled flags)
	service, err := cli.GetService(vo.GetServiceParam{
		ServiceName: serviceName,
		GroupName:   groupName,
	})
	if err != nil {
		return nil, err
	}
	return service.Hosts, nil
}

// GetTmsFsmcInstancesDefault fetches all instances of service "tms-fsmc" in the default namespace.
// In Nacos, the default (public) namespace ID is "public" and default group is "DEFAULT_GROUP".
func GetTmsFsmcInstancesDefault(serverAddrs []string, namespaceId, serviceName, groupName string) ([]model.Instance, error) {
	return GetAllServiceInstances(serverAddrs, namespaceId, serviceName, groupName)
}

// SelectHealthyInstances is a helper to get only healthy instances if needed
func SelectHealthyInstances(serverAddrs []string, namespaceId, serviceName, groupName string) ([]model.Instance, error) {
	serverConfigs := buildServerConfigs(serverAddrs)
	clientConfig := constant.ClientConfig{NamespaceId: namespaceId, TimeoutMs: 5000, NotLoadCacheAtStart: true}
	cli, err := clients.NewNamingClient(vo.NacosClientParam{ClientConfig: &clientConfig, ServerConfigs: serverConfigs})
	if err != nil {
		return nil, err
	}
	instances, err := cli.SelectInstances(vo.SelectInstancesParam{
		ServiceName: serviceName,
		GroupName:   groupName,
		HealthyOnly: true,
	})
	if err != nil {
		return nil, err
	}
	return instances, nil
}
