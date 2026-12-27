package ui

import (
	"testing"

	c "github.com/achannarasappa/ticker/v5/internal/common"
	mon "github.com/achannarasappa/ticker/v5/internal/monitor"
	tea "github.com/charmbracelet/bubbletea"
	"gopkg.in/yaml.v2"
)

func TestGroupSort(t *testing.T) {
	var ctx c.Context
	config := `sort: alpha
groups:
  - name: indices
    sort: user
  - name: stocks
`

	err := yaml.Unmarshal([]byte(config), &ctx.Config)
	if err != nil {
		t.Fatal(err)
	}

	for _, group := range ctx.Config.AssetGroup {
		ctx.Groups = append(ctx.Groups, c.AssetGroup{ConfigAssetGroup: group})
	}

	monitor := &mon.Monitor{}
	if err := monitor.SetOnUpdate(mon.ConfigUpdateFns{
		OnUpdateAssetQuote:      func(string, c.AssetQuote, int) {},
		OnUpdateAssetGroupQuote: func(c.AssetGroupQuote, int) {},
	}); err != nil {
		t.Fatal(err)
	}

	model := NewModel(c.Dependencies{}, ctx, monitor, "")
	if model.currentSort != "user" {
		t.Errorf("initial sort = %q, want user", model.currentSort)
	}

	model.Update(tea.KeyMsg{Type: tea.KeyTab})
	if model.currentSort != "alpha" {
		t.Errorf("inherited sort = %q, want alpha", model.currentSort)
	}

	model.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if model.currentSort != "user" {
		t.Errorf("restored sort = %q, want user", model.currentSort)
	}
}
