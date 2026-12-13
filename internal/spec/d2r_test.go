package spec

import (
	"encoding/json"
	"strings"
	"testing"
)

// The test profile for Hellforged's D2R client, added from a link, is valid.
func TestD2RExample(t *testing.T) {
	p, err := ParseProfile(readFile(t, "../../examples/hellforged-d2r.json"))
	if err != nil {
		t.Fatal(err)
	}
	if p.D2R == nil || p.D2R.ModServer != "hellforged" || p.D2R.ModArchive != "hellforged.mpq" {
		t.Errorf("d2r = %+v", p.D2R)
	}
	if p.Launch.ExePath() != "d2r-client.exe" || p.Launch.InstanceLimit() != 1 || p.Auth == nil {
		t.Errorf("launch = %+v, auth = %+v", p.Launch, p.Auth)
	}
}

// editD2R changes the D2R example profile.
func editD2R(t *testing.T, change func(map[string]interface{})) []byte {
	t.Helper()

	var doc map[string]interface{}
	if err := json.Unmarshal(readFile(t, "../../examples/hellforged-d2r.json"), &doc); err != nil {
		t.Fatal(err)
	}
	change(doc)
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestD2RRules(t *testing.T) {
	launch := func(d map[string]interface{}) map[string]interface{} { return d["launch"].(map[string]interface{}) }
	d2r := func(d map[string]interface{}) map[string]interface{} { return d["d2r"].(map[string]interface{}) }

	tests := []struct {
		name   string
		change func(map[string]interface{})
		want   string
	}{
		{"no auth", func(d map[string]interface{}) {
			delete(d, "auth")
			launch(d)["setGateways"] = true
		}, "auth is required"},
		{"no exe", func(d map[string]interface{}) { delete(launch(d), "exe") }, "launch.exe must name the client"},
		{"flags", func(d map[string]interface{}) { launch(d)["allowedFlags"] = []string{"-w"} }, "must be empty"},
		{"boxes", func(d map[string]interface{}) { launch(d)["maxInstances"] = 2 }, "maxInstances must be 1"},
		{"linked archives", func(d map[string]interface{}) { d["game"].(map[string]interface{})["baseArchives"] = "link" }, "must be parent"},
		{"base files", func(d map[string]interface{}) {
			d["game"].(map[string]interface{})["baseFiles"] = []interface{}{map[string]interface{}{"path": "D2.LNG", "sha256": strings.Repeat("a", 64)}}
		}, "baseFiles must be empty"},
		{"archive alone", func(d map[string]interface{}) { delete(d2r(d), "modServer") }, "go together"},
		{"own mod", func(d map[string]interface{}) { d2r(d)["modServer"] = "hellforged-d2r" }, "another server's id"},
		{"reserved archive name", func(d map[string]interface{}) { d2r(d)["modArchive"] = "con.mpq" }, "reserved"},
		{"archive outside", func(d map[string]interface{}) { d2r(d)["modArchive"] = "../hellforged.mpq" }, ""},
		{"unknown field", func(d map[string]interface{}) { d2r(d)["exe"] = "D2R.exe" }, ""},
		{"component flags", func(d map[string]interface{}) {
			d["components"] = []interface{}{map[string]interface{}{"id": "hd", "name": "HD", "flags": []string{"-hd"},
				"versions": []interface{}{map[string]interface{}{"id": "1", "manifest": "https://hf-files.diablo2.org/hd.json"}}}}
		}, "launch flags"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseProfile(editD2R(t, tt.change))
			if err == nil {
				t.Fatal("accepted")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not mention %q", err, tt.want)
			}
		})
	}

	// A D2R client with no mod plays with D2R's own tables.
	if _, err := ParseProfile(editD2R(t, func(d map[string]interface{}) { d["d2r"] = map[string]interface{}{} })); err != nil {
		t.Errorf("no mod: %v", err)
	}
}

// A profile without d2r is untouched by its rules, flags and all.
func TestD2RRulesOnlyForD2R(t *testing.T) {
	p := exampleProfile(t)
	if p.D2R != nil {
		t.Fatalf("d2r = %+v", p.D2R)
	}
}
