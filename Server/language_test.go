package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLocales(t *testing.T) {
	data, err := assets.ReadFile("web/locales.js")
	if err != nil {
		t.Fatal(err)
	}
	body := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(string(data)), "// prettier-ignore\nconst messages = "), ";")
	var locales map[string]map[string]string
	if err = json.Unmarshal([]byte(body), &locales); err != nil {
		t.Fatal(err)
	}
	for _, lang := range strings.Fields("en th ru uk zh-Hans zh-Hant ja ko es pt-BR fr de ar hi id vi") {
		if locales[lang]["language"] == "" {
			t.Errorf("missing %s", lang)
		}
	}
	for lang, dict := range locales {
		for k := range locales["en"] {
			if strings.TrimSpace(dict[k]) == "" {
				t.Errorf("%s missing %s", lang, k)
			}
		}
	}
}
