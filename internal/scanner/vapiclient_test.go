package scanner

import "testing"

func TestVapiClientImports(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import { VapiClient } from "@vapi-ai/server-sdk";
const client = new VapiClient({ token: process.env.VAPI_API_KEY! });
await client.calls.list();
`})
	wantTiers(t, inv, map[string]string{"vapi": TierCalled})
	inv, _ = scanTree(t, map[string]string{"app.ts": `import { VapiClient } from "./local";
const client = new VapiClient();
`})
	wantTiers(t, inv, map[string]string{"vapi": ""})
}
