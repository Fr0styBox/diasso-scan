package scanner

import "testing"

func TestRetellUsage(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from retell import Retell
client = Retell(api_key=key)
agents = client.agent.list()
`})
	wantTiers(t, inv, map[string]string{"retell": TierCalled})
}

func TestRetellUnrelatedClient(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import Retell from "retell-local";
new Retell();
`})
	wantTiers(t, inv, map[string]string{"retell": ""})
}

func TestRetellAlternateSDK(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import Retell from "retell-sdk";
const client = new Retell();
await client.agent.list();
`})
	wantTiers(t, inv, map[string]string{"retell": TierCalled})
}
