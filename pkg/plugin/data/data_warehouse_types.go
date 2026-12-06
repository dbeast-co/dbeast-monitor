package data

import (
	"strconv"
	"strings"
)

type Project struct {
	ClusterId                  string                  `json:"cluster_id"`
	ClusterConnectionSettings  EnvironmentConfig       `json:"cluster_connection_settings"`
	MonitoringClusterInjection []ConfigurationCheckbox `json:"monitoring_cluster_injection"`
	LogstashConfigurations     LogstashConfigurations  `json:"logstash_configurations"`
}

type Credentials struct {
	Host                  string `json:"host"`
	AuthenticationEnabled bool   `json:"authentication_enabled"`
	Username              string `json:"username"`
	Password              string `json:"password"`
	Status                string `json:"status"`
}

type EnvironmentConfig struct {
	Prod struct {
		Elasticsearch Credentials `json:"elasticsearch"`
		Kibana        Credentials `json:"kibana"`
	} `json:"prod"`
	Mon struct {
		Elasticsearch Credentials `json:"elasticsearch"`
		Grafana       Credentials `json:"grafana"`
	} `json:"mon"`
}

type LogstashHost struct {
	ServerAddress      string `json:"server_address"`
	LogstashApiHost    string `json:"logstash_api_host"`
	LogstashLogsFolder string `json:"logstash_logs_folder"`
}

type LogstashConfigurations struct {
	EsMonitoringConfigurationFiles       []ConfigurationCheckbox              `json:"es_monitoring_configuration_files"`
	LogstashMonitoringConfigurationFiles LogstashMonitoringConfigurationFiles `json:"logstash_monitoring_configuration_files"`
}

type LogstashMonitoringConfigurationFiles struct {
	Configurations []ConfigurationCheckbox `json:"configurations"`
	Hosts          []LogstashHost          `json:"hosts"`
}

type ConfigurationCheckbox struct {
	Label     string `json:"label"`
	Id        string `json:"id"`
	IsChecked bool   `json:"is_checked"`
}

type FirstIndex struct {
	Name    string
	Content string
}

type BackCompatibilityVersions struct {
	GrafanaDataSourceTemplates      []VersionObject `json:"grafana_data_source_templates"`
	AppComponents                   []VersionObject `json:"app_components"`
	ElasticsearchILMPolicies        []VersionObject `json:"elasticsearch_ilm_policies"`
	ElasticsearchIndexTemplates     []VersionObject `json:"elasticsearch_index_templates"`
	ElasticsearchComponentTemplates []VersionObject `json:"elasticsearch_component_templates"`
	ElasticsearchIndexList          []VersionObject `json:"elasticsearch_index_list"`
	LogstashConfigFiles             []VersionObject `json:"logstash_config_files"`
}

type VersionObject struct {
	Name                            string `json:"name"`
	MinCompatibleVersion            string `json:"min_compatible_version"`
	MinCompatibleAppFormatedVersion int    `json:"min_compatible_version_int"`
}

func GenerateVersionObject(name string, minCompatibleVersion string) VersionObject {
	return VersionObject{
		Name:                            name,
		MinCompatibleVersion:            minCompatibleVersion,
		MinCompatibleAppFormatedVersion: formatVersion(minCompatibleVersion),
	}
}

func formatVersion(version string) int {
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(version), "v"), ".")
	result := 0
	for i := 0; i < 3; i++ {
		n := 0
		if i < len(parts) {
			n, _ = strconv.Atoi(parts[i])
		}
		result = result*100 + n
	}
	return result
}
