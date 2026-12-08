package config

import (
	"app/backend/types"
	"testing"
)

func TestSaveConfigUpdatesOnlySelectedSection(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	app := &AppConfig{}
	save := func(update types.ConfigUpdate) {
		t.Helper()
		if err := app.SaveConfig(update); err != "" {
			t.Fatal(err)
		}
	}
	old := app.GetConfig()
	save(types.ConfigUpdate{Connects: []types.Connect{{Id: 1, Name: "new cluster"}}})
	prefs := &types.Preferences{Width: old.Width + 10, Height: old.Height, Language: "ja", Theme: "light"}
	save(types.ConfigUpdate{Preferences: prefs})
	got := app.GetConfig()
	if got.Width != prefs.Width || got.Language != prefs.Language || len(got.Connects) != 1 || got.Connects[0].Name != "new cluster" {
		t.Fatalf("unexpected preferences or connection list: %+v", got)
	}
	if err := app.SaveConfig(types.ConfigUpdate{Preferences: prefs, Connects: []types.Connect{}}); err == "" {
		t.Fatal("accepted a mixed config update")
	}
	save(types.ConfigUpdate{Connects: []types.Connect{}})
	got = app.GetConfig()
	if got.Theme != prefs.Theme || got.Width != prefs.Width || got.Connects == nil || len(got.Connects) != 0 {
		t.Fatalf("unexpected config after clearing connections: %+v", got)
	}
}
