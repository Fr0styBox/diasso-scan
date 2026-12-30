package scanner

import "testing"

// Issue #127: Google Cloud Text-to-Speech via its SDKs (Google's quickstart
// samples) must produce a called-in-code row.
func TestIssue127GoogleTextToSpeech(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"python", map[string]string{
			"requirements.txt": "google-cloud-texttospeech\n",
			"speak.py": "from google.cloud import texttospeech\n\n" +
				"client = texttospeech.TextToSpeechClient()\n" +
				"synthesis_input = texttospeech.SynthesisInput(text=\"Hello, World!\")\n" +
				"response = client.synthesize_speech(input=synthesis_input, voice=voice, audio_config=audio_config)\n",
		}, TierCalled},
		{"python v1", map[string]string{"speak.py": "from google.cloud import texttospeech_v1\n\nclient = texttospeech_v1.TextToSpeechClient()\n"}, TierCalled},
		{"node", map[string]string{
			"package.json": `{"dependencies":{"@google-cloud/text-to-speech":"^7.3.1"}}`,
			"speak.js": "const textToSpeech = require('@google-cloud/text-to-speech');\n" +
				"const client = new textToSpeech.TextToSpeechClient();\n" +
				"await client.synthesizeSpeech(request);\n",
		}, TierCalled},
		{"go", map[string]string{"main.go": "package main\n\n" +
			"import (\n\t\"context\"\n\n\ttexttospeech \"cloud.google.com/go/texttospeech/apiv1\"\n)\n\n" +
			"func main() {\n\tclient, _ := texttospeech.NewClient(context.Background())\n\tclient.SynthesizeSpeech(context.Background(), req)\n}\n"}, TierCalled},
		{"rest", map[string]string{"app.js": "fetch('https://texttospeech.googleapis.com/v1/text:synthesize', {method: 'POST', body});\n"}, TierCalled},
		{"own class of the same name", map[string]string{"app.py": "class TextToSpeechClient:\n    pass\n\nclient = TextToSpeechClient()\n"}, ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			inv, _ := scanTree(t, tt.files)
			wantTiers(t, inv, map[string]string{"google-tts": tt.want})
		})
	}
}
