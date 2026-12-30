package scanner

import "testing"

func TestSteelUsage(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from steel import Steel
client = Steel(steel_api_key=key)
session = client.sessions.create()
`})
	wantTiers(t, inv, map[string]string{"steel": TierCalled})
}

func TestSteelUnrelatedClient(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from steelworks import Steel
material = Steel()
`})
	wantTiers(t, inv, map[string]string{"steel": ""})
}

func TestSteelAlternateSDK(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import Steel from "steel-sdk";
const client = new Steel();
await client.sessions.create();
`})
	wantTiers(t, inv, map[string]string{"steel": TierCalled})
}
