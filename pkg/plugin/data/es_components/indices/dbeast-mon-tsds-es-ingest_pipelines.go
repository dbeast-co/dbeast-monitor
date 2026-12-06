package indices

import dataWarehouse "github.com/dbeast/dbeastmonitor/pkg/plugin/data"

func init() {
	const componentName = "dbeast-mon-tsds-es-ingest_pipelines"
	const dbeastMinimalCompatibleVersion = "0.0.0"
	dataWarehouse.AppendIndex(componentName, dbeastMinimalCompatibleVersion)
}
