package scanner

import "testing"

func TestDigitalOceanInference(t *testing.T) {
	// The streaming chat sample from pydo's README, print loop shortened.
	const chat = `import os
from pydo.inference import Client

client = Client(token=os.environ["DIGITALOCEAN_TOKEN"])  # PAT with full access scope

stream = client.chat.completions.create(
    model="llama3.3-70b-instruct",
    messages=[{"role": "user", "content": "Tell me some fun facts about sharks"}],
    max_tokens=512,
    stream=True,
)

for chunk in stream:
    if chunk.choices:
        print(chunk.choices[0].delta.get("content") or "", end="", flush=True)
`
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"sync client", map[string]string{"requirements.txt": "pydo\n", "chat.py": chat}, TierCalled},
		{"async client", map[string]string{"chat.py": `import os
from pydo.inference.aio import Client

async def ask():
    client = Client(token=os.environ["DIGITALOCEAN_TOKEN"])
    return await client.chat.completions.create(model="llama3.3-70b-instruct", messages=[])
`}, TierCalled},
		{"openai SDK pointed at the host", map[string]string{"app.py": `from openai import OpenAI

client = OpenAI(base_url="https://inference.do-ai.run/v1", api_key=key)
client.chat.completions.create(model="llama3.3-70b-instruct", messages=[])
`}, TierCalled},
		// pydo is also the SDK for droplets, SSH keys and the rest of DigitalOcean.
		{"infrastructure only", map[string]string{"requirements.txt": "pydo\n", "keys.py": `import os
from pydo import Client

client = Client(token=os.environ["DIGITALOCEAN_TOKEN"])
client.ssh_keys.list()
client.droplets.list()
`}, ""},
		{"async infrastructure only", map[string]string{"requirements.txt": "pydo\n", "d.py": "from pydo.aio import Client\nclient = Client(token=token)\n"}, ""},
		{"dependency only", map[string]string{"requirements.txt": "pydo>=0.29\n", "pyproject.toml": "[project]\nname = \"x\"\ndependencies = [\"pydo\"]\n"}, ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			inv, _ := scanTree(t, tt.files)
			wantTiers(t, inv, map[string]string{"digitalocean-inference": tt.want})
		})
	}
}
