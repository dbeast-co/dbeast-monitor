package indices

import dataWarehouse "github.com/dbeast/dbeastmonitor/pkg/plugin/data"

func init() {
	const componentName = "dbeast-mon-index-es-index-stats-status"
	const dbeastMinimalCompatibleVersion = "0.0.0"
	dataWarehouse.AppendIndex(componentName, dbeastMinimalCompatibleVersion)
}
