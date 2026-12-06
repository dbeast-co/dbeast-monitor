package indices

import dataWarehouse "github.com/dbeast/dbeastmonitor/pkg/plugin/data"

func init() {
	const componentName = "dbeast-mon-index-logstash-logs-pipelines-ports-status"
	const dbeastMinimalCompatibleVersion = "0.0.0"
	dataWarehouse.AppendIndex(componentName, dbeastMinimalCompatibleVersion)
}
