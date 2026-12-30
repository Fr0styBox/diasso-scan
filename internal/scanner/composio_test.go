package scanner

import "testing"

func TestComposio(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"typescript", map[string]string{
			"package.json": `{"dependencies":{"@composio/core":"^0.36.0"}}`,
			"tools.ts": `import { Composio } from '@composio/core';
const composio = new Composio({ apiKey: process.env.COMPOSIO_API_KEY });
const session = await composio.create('user_123');
const tools = await session.tools();`,
		}, TierCalled},
		{"python", map[string]string{
			"requirements.txt": "composio\n",
			"tools.py": `from composio import Composio
composio = Composio()
session = composio.create(user_id="user_123")
tools = session.tools()`,
		}, TierCalled},
		{"manifest only", map[string]string{
			"package.json": `{"dependencies":{"@composio/core":"^0.36.0"}}`,
		}, TierMentioned},
		{"unrelated package", map[string]string{
			"package.json": `{"dependencies":{"composio-other":"^1.0.0"}}`,
			"tools.ts": `import { compose } from 'composio-other';
compose();`,
		}, ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			inv, _ := scanTree(t, tt.files)
			wantTiers(t, inv, map[string]string{"composio": tt.want})
		})
	}
}
