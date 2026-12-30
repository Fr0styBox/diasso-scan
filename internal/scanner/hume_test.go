package scanner

import "testing"

func TestHumeUsage(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import { DecisionsClient } from "@humeai/audio-decisions";
const client = new DecisionsClient({ apiKey: process.env.HUME_API_KEY });
await client.decisions.create({ file, request });
`})
	wantTiers(t, inv, map[string]string{"hume": TierCalled})
}

func TestHumeUnrelatedClient(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.ts": `import { HumeClient } from "hume";
const client = new HumeClient();
`})
	wantTiers(t, inv, map[string]string{"hume": ""})
}

func TestHumeAlternateSDK(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app.py": `from hume_expression_measurement import ExpressionMeasurementClient
client = ExpressionMeasurementClient(api_key=key)
`})
	wantTiers(t, inv, map[string]string{"hume": TierCalled})
}
