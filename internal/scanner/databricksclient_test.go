package scanner

import "testing"

func TestDatabricksClientImports(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"chat.py": `from databricks_openai import DatabricksOpenAI
client = DatabricksOpenAI()
client.chat.completions.create(model="sample", messages=messages)
`})
	wantTiers(t, inv, map[string]string{"databricks": TierCalled})
	inv, _ = scanTree(t, map[string]string{"app.py": `from databricks.sdk import WorkspaceClient
workspace = WorkspaceClient()
`})
	wantTiers(t, inv, map[string]string{"databricks": ""})
}
