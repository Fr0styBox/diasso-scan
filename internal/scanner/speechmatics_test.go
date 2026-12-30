package scanner

import "testing"

func TestSpeechmaticsDetection(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"batch", map[string]string{
			"requirements.txt": "speechmatics-batch\n",
			"transcribe.py": `import asyncio
import os
from speechmatics.batch import AsyncClient

async def main():
    client = AsyncClient(api_key=os.getenv("SPEECHMATICS_API_KEY"))
    result = await client.transcribe("audio.wav")
    print(result.transcript_text)
    await client.close()

asyncio.run(main())
`,
		}, TierCalled},
		{"realtime", map[string]string{
			"requirements.txt": "speechmatics-rt\n",
			"stream.py": `import os
from speechmatics.rt import AsyncClient, TranscriptionConfig, AudioFormat, AudioEncoding

async def main():
    client = AsyncClient(api_key=os.getenv("SPEECHMATICS_API_KEY"))
    await client.start_session(
        transcription_config=TranscriptionConfig(language="en", enable_partials=True),
        audio_format=AudioFormat(encoding=AudioEncoding.PCM_S16LE, sample_rate=16000),
    )
`,
		}, TierCalled},
		{"direct API", map[string]string{
			"transcribe.py": "import requests\nrequests.post('https://asr.api.speechmatics.com/v2/jobs', files={'data_file': audio})\n",
		}, TierCalled},
		{"batch dependency only", map[string]string{
			"requirements.txt": "speechmatics-batch\n",
		}, TierMentioned},
		{"realtime dependency only", map[string]string{
			"requirements.txt": "speechmatics-rt\n",
		}, TierMentioned},
		{"unrelated module and package", map[string]string{
			"requirements.txt": "speechmatics-helper\n",
			"local.py":         "from speechmatics_helper import AsyncClient\nclient = AsyncClient()\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, tc.files)
			wantTiers(t, inv, map[string]string{"speechmatics": tc.want})
		})
	}
}
