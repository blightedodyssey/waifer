package copilot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strings"
)

// The local model is small (Qwen2.5 0.5B), so it only interprets the mood:
// it picks named hues and three style knobs from fixed enums, and Waifer's
// OKLCH generator builds the 16 ANSI slots. Asked for raw hex values, it put
// red into every slot or answered "nord" with web primaries.
var hueNames = sortedHueNames()

var paletteSchema = `{
	"type": "object",
	"properties": {
		"hue": {"enum": ` + hueNames + `},
		"secondary": {"enum": ` + hueNames + `},
		"saturation": {"enum": ["muted", "soft", "balanced", "vivid"]},
		"depth": {"enum": ["deep", "standard"]},
		"harmony": {"enum": ["monochrome", "analogous", "complementary", "full"]}
	},
	"required": ["hue", "secondary", "saturation", "depth", "harmony"],
	"additionalProperties": false
}`

const moodSystemPrompt = `You pick the colors of a desktop theme from a mood description.
Answer with JSON: "hue" is the main color the mood evokes, "secondary" is a contrasting supporting color, "saturation" is how colorful it feels, "depth" is "deep" for dark, night or moody scenes and "standard" otherwise, "harmony" is how much every color should lean toward those two: "monochrome" for one-color moods, "analogous" for nature and earthy moods, "complementary" for two-tone moods, "full" for colorful or rainbow moods.
Examples:
"warm sunset over the ocean" -> {"hue":"orange","secondary":"blue","saturation":"vivid","depth":"standard","harmony":"complementary"}
"deep forest at night" -> {"hue":"green","secondary":"gold","saturation":"balanced","depth":"deep","harmony":"analogous"}
"cherry blossom spring" -> {"hue":"pink","secondary":"green","saturation":"soft","depth":"standard","harmony":"analogous"}
"rainy city, calm" -> {"hue":"blue","secondary":"teal","saturation":"muted","depth":"deep","harmony":"monochrome"}
"carnival" -> {"hue":"red","secondary":"yellow","saturation":"vivid","depth":"standard","harmony":"full"}`

func sortedHueNames() string {
	names := make([]string, 0, len(namedHues))
	for name := range namedHues {
		names = append(names, name)
	}
	sort.Strings(names)
	data, _ := json.Marshal(names)
	return string(data)
}

// infer sends the mood prompt to an OpenAI-compatible chat endpoint: the
// local runtime or a BYOK cloud provider.
func infer(ctx context.Context, client *http.Client, chatURL, model, key, prompt string, light bool) (string, error) {
	payload, err := json.Marshal(map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": moodSystemPrompt},
			{"role": "user", "content": prompt},
		},
		"max_tokens":  100,
		"temperature": .2,
		"response_format": map[string]any{
			"type":        "json_schema",
			"json_schema": map[string]any{"name": "palette", "strict": true, "schema": json.RawMessage(paletteSchema)},
		},
	})
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, chatURL, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+key)
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("palette model request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("palette model returned HTTP %d", response.StatusCode)
	}
	var decoded struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	err = json.NewDecoder(io.LimitReader(response.Body, 32<<10)).Decode(&decoded)
	if err != nil || len(decoded.Choices) == 0 || decoded.Choices[0].Message.Content == "" {
		return "", fmt.Errorf("palette model returned no valid completion")
	}
	return decoded.Choices[0].Message.Content, nil
}

var saturationScale = map[string]float64{"muted": .52, "soft": .75, "balanced": 1, "vivid": 1.3}

// ParseModelPalette accepts only the model's mood schema and builds the
// palette with the OKLCH generator. A preset or hue named in the prompt
// outranks the model's reading of it, so "nord" stays Nord.
func ParseModelPalette(data, prompt string, light bool) (Palette, error) {
	if len(data) > 4096 {
		return Palette{}, fmt.Errorf("local palette output was too large")
	}
	var decoded struct {
		Hue        string `json:"hue"`
		Secondary  string `json:"secondary"`
		Saturation string `json:"saturation"`
		Depth      string `json:"depth"`
		Harmony    string `json:"harmony"`
	}
	decoder := json.NewDecoder(strings.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&decoded); err != nil || decoder.Decode(new(any)) != io.EOF {
		return Palette{}, fmt.Errorf("local palette output was not one valid JSON object")
	}
	hue, okHue := namedHues[decoded.Hue]
	secondary, okSecondary := namedHues[decoded.Secondary]
	scale, okScale := saturationScale[decoded.Saturation]
	pull, okHarmony := harmonyPull[decoded.Harmony]
	okHarmony = okHarmony || decoded.Harmony == "" // older outputs omit it
	if !okHue || !okSecondary || !okScale || !okHarmony || (decoded.Depth != "deep" && decoded.Depth != "standard") {
		return Palette{}, fmt.Errorf("local palette output used an unknown hue or style")
	}

	style, opts, explicit := parseMood(prompt)
	if !explicit {
		style.hue, style.accent, style.secondary = hue, hue, secondary
		style.chroma = math.Min(style.chroma*scale, .26)
		style.harmony = pull
	} else if style.harmony == 0 {
		style.harmony = pull
	}
	style.label = "Model palette"
	opts.dark = opts.dark || decoded.Depth == "deep"
	return buildMoodPalette(style, opts, light), nil
}
