package scanner

import (
	"regexp"
	"strings"
)

// Rust (QA W1): Cargo.toml crates, `use` imports, base-URL constants
// and requests (shared host rules), rig and async-openai clients.
// ponytail: line regexes; a lifetime ('a) can confuse the per-line quote
// tracking of comments, which only loses evidence on that line.

var crateProviders = map[string]string{
	"async-openai": "openai", "openai-api-rs": "openai", "async-anthropic": "anthropic", "anthropic-sdk": "anthropic",
	"misanthropic": "anthropic", "aws-sdk-bedrockruntime": "bedrock", "aws-sdk-bedrockagentruntime": "bedrock",
	"gemini-rust": "google-gemini", "google-generative-ai-rs": "google-gemini", "mistralai-client": "mistral",
	"ollama-rs": "ollama", "qdrant-client": "qdrant", "pinecone-sdk": "pinecone", "rig-core": "rig", "rig": "rig",
	"langchain-rust": "langchain", "genai": "rust-genai",
}

var (
	cargoDepRe = regexp.MustCompile(`^\s*([A-Za-z][\w-]*)\s*=`)
	rsUseRe    = regexp.MustCompile(`^\s*(?:pub(?:\([^)]*\))?\s+)?use\s+(\w+)`)
	// rsRigRe: rig provider clients (rig::providers::openai::Client::from_env()).
	rsRigRe = regexp.MustCompile(`\b(\w+)::Client::(?:new|from_env|builder|from_url)\b`)
	// rsOpenAIRe: async-openai's client; its base URL comes from with_api_base.
	rsOpenAIRe  = regexp.MustCompile(`\bClient::(?:new|with_config)\(`)
	rsAPIBaseRe = regexp.MustCompile(`with_api_base\(\s*`)
	// rsAliasRe: a crate imported under another name (use aws_sdk_bedrockruntime as bedrock;).
	rsAliasRe = regexp.MustCompile(`^\s*(?:pub(?:\([^)]*\))?\s+)?use\s+(\w+)\s+as\s+(\w+)\s*;`)
	// rsAwsCtorRe: an AWS SDK client built through such an alias
	// (bedrock::Client::new(&config)); the full crate path is in the provider's Calls.
	rsAwsCtorRe = regexp.MustCompile(`\b(\w+)::Client::(?:new|from_conf)\(`)
)

// rigProv: rig's provider modules.
var rigProv = map[string]string{
	"openai": "openai", "anthropic": "anthropic", "gemini": "google-gemini", "cohere": "cohere", "perplexity": "perplexity",
	"xai": "xai", "deepseek": "deepseek", "groq": "groq", "mistral": "mistral", "ollama": "ollama", "openrouter": "openrouter",
	"together": "together", "azure": "azure-openai", "huggingface": "huggingface", "voyageai": "voyage", "moonshot": "moonshot",
}

func crateID(name string) string { return crateProviders[strings.ReplaceAll(name, "_", "-")] }

// cargoNames keeps line numbers and returns the crate declared on each line
// of a [dependencies] / [workspace.dependencies] table (dev and build
// dependencies are not the product). A dependency can also be its own table,
// [dependencies.async-openai], in which case the header declares the crate
// and the lines under it are its version and features, not more crates.
func cargoNames(raw []string) []string {
	out := make([]string, len(raw))
	deps := false
	for i, l := range raw {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			deps = false
			segs := cargoTable(t)
			for j, seg := range segs {
				if seg != "dependencies" || !(j == 0 || j == 1 && segs[0] == "workspace" || j == 2 && segs[0] == "target") {
					continue
				}
				switch {
				case j == len(segs)-1:
					deps = true
				case j == len(segs)-2:
					out[i] = segs[j+1]
				}
			}
			continue
		}
		if m := cargoDepRe.FindStringSubmatch(l); deps && m != nil {
			out[i] = m[1]
		}
	}
	return out
}

// cargoTable splits a TOML table header into its dotted key segments,
// unquoting each one, so [target.'cfg(unix)'.dependencies] splits into
// target, cfg(unix), dependencies. It returns nil for anything that is not
// a plain table header (an array of tables, or trailing text that is not a
// comment).
func cargoTable(t string) []string {
	if strings.HasPrefix(t, "[[") {
		return nil
	}
	var segs []string
	var seg strings.Builder
	quote := byte(0)
	for i := 1; i < len(t); i++ {
		c := t[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				seg.WriteByte(c)
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '.':
			segs = append(segs, strings.TrimSpace(seg.String()))
			seg.Reset()
		case c == ']':
			if rest := strings.TrimSpace(t[i+1:]); rest != "" && !strings.HasPrefix(rest, "#") {
				return nil
			}
			return append(segs, strings.TrimSpace(seg.String()))
		default:
			seg.WriteByte(c)
		}
	}
	return nil
}

// rustLines blanks #[cfg(test)] items (inline unit-test modules), keeping
// line numbers. ponytail: brace counting without string awareness; a brace
// inside a string in a test module can end the blanking early.
func rustLines(raw []string) []string {
	out := stripBlockComments(raw)
	for i := 0; i < len(out); i++ {
		if strings.TrimSpace(out[i]) != "#[cfg(test)]" {
			continue
		}
		depth, opened := 0, false
		for ; i < len(out); i++ {
			depth += strings.Count(out[i], "{") - strings.Count(out[i], "}")
			opened = opened || strings.Contains(out[i], "{")
			done := opened && depth <= 0 || !opened && strings.HasSuffix(strings.TrimSpace(out[i]), ";")
			out[i] = ""
			if done {
				break
			}
		}
	}
	return out
}

// rustFindings: the Rust-only shapes on one line.
func rustFindings(line string, lines []string, i int, uses map[string]bool, f func(kind, prov, match string) Finding) (out []Finding) {
	if m := rsUseRe.FindStringSubmatch(line); m != nil {
		if id := crateID(m[1]); id != "" {
			out = append(out, f("import", id, m[1]))
		}
	}
	if m := rsRigRe.FindStringSubmatch(line); m != nil && uses["rig"] && rigProv[m[1]] != "" {
		out = append(out, f("vendor-call", rigProv[m[1]], m[0]+"() (rig)"))
	}
	if m := rsAwsCtorRe.FindStringSubmatch(line); m != nil && uses["bedrock as "+m[1]] {
		out = append(out, f("vendor-call", "bedrock", m[0]+")"))
	}
	if loc := rsOpenAIRe.FindStringIndex(line); loc != nil && uses["async_openai"] {
		host, set := "", false
		w := window(lines, i, loc[1]-1)
		if l := rsAPIBaseRe.FindStringIndex(w); l != nil {
			set = true
			if m := hostPortRe.FindStringSubmatch(argValue(w[l[1]:])); m != nil {
				host = strings.ToLower(m[1])
			}
		} else if strings.Contains(line, "with_config") { // the config is built on another line of the file
			var bases []string
			for _, l := range lines {
				if rsAzureRe.MatchString(l) {
					bases = append(bases, "azure")
				} else if b := rsAPIBaseRe.FindStringIndex(l); b != nil {
					h := ""
					if m := hostPortRe.FindStringSubmatch(argValue(l[b[1]:])); m != nil {
						h = strings.ToLower(m[1])
					}
					bases = append(bases, h)
				}
			}
			if len(bases) == 1 && bases[0] != "" {
				host, set = bases[0], true
			}
		}
		out = append(out, carrierCall(f, "async_openai::Client", host, "", set))
	}
	return out
}

// rustUses: the crates a Rust file imports (use x::..., or x::path in code),
// plus "bedrock as <alias>" for an aliased Bedrock crate.
func rustUses(lines []string) map[string]bool {
	u := map[string]bool{}
	for _, l := range lines {
		if m := rsUseRe.FindStringSubmatch(l); m != nil {
			u[m[1]] = true
		}
		if m := rsAliasRe.FindStringSubmatch(l); m != nil && crateID(m[1]) == "bedrock" {
			u["bedrock as "+m[2]] = true
		}
		for _, c := range []string{"rig", "async_openai"} {
			if strings.Contains(l, c+"::") {
				u[c] = true
			}
		}
	}
	return u
}
