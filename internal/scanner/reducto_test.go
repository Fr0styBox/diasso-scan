package scanner

import "testing"

func TestReductoUsage(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from reducto import Reducto
client = Reducto(api_key=key)
result = client.parse.run(document=doc)
`})
	wantTiers(t, inv, map[string]string{"reducto": TierCalled})
}

func TestReductoUnrelatedClient(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import Reducto from "reducto-local";
new Reducto();
`})
	wantTiers(t, inv, map[string]string{"reducto": ""})
}

func TestReductoAlternateSDK(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import Reducto from "reductoai";
const client = new Reducto();
await client.parse.run({document: doc});
`})
	wantTiers(t, inv, map[string]string{"reducto": TierCalled})
}
