package scanner

import "testing"

func TestAzureTranslatorDetection(t *testing.T) {
	cases := []struct {
		name string
		file string
		src  string
		want map[string]string
	}{
		{"Python REST", "app.py", `import requests
endpoint = "https://api.cognitive.microsofttranslator.com"
requests.post(endpoint + "/translate", params={"api-version": "3.0", "to": "de"}, json=[{"Text": "hello"}])
`, map[string]string{"azure-translator": TierCalled, "azure-openai": ""}},
		{"Python SDK", "app.py", `from azure.ai.translation.text import TextTranslationClient

def translate(credential):
    client = TextTranslationClient(credential=credential)
    return client.translate(body=[{"text": "hello"}], to_language=["de"])
`, map[string]string{"azure-translator": TierCalled, "azure-openai": ""}},
		{"npm SDK", "app.js", `import TextTranslationClient from '@azure-rest/ai-translation-text';
export function translate(credential) {
  const client = TextTranslationClient(credential);
  return client.path('/translate').post({ queryParameters: { to: ['de'] }, body: [{ text: 'hello' }] });
}
`, map[string]string{"azure-translator": TierCalled, "azure-openai": ""}},
		{"shared Cognitive Services host", "app.py", `import requests
requests.post("https://example.cognitiveservices.azure.com/vision/v3.2/analyze")
`, map[string]string{"azure-translator": ""}},
		{"Azure OpenAI", "app.py", `import requests
requests.post("https://example.openai.azure.com/openai/deployments/demo/chat/completions")
`, map[string]string{"azure-translator": "", "azure-openai": TierCalled}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, map[string]string{tc.file: tc.src})
			wantTiers(t, inv, tc.want)
		})
	}
}
