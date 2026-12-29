package summary_test

import (
	"strings"

	"github.com/achannarasappa/ticker/v5/internal/asset"
	c "github.com/achannarasappa/ticker/v5/internal/common"
	. "github.com/achannarasappa/ticker/v5/internal/ui/component/summary"

	"github.com/acarl005/stripansi"
	tea "github.com/charmbracelet/bubbletea"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func removeFormatting(text string) string {
	return stripansi.Strip(text)
}

var _ = Describe("Summary", func() {

	ctxFixture := c.Context{Reference: c.Reference{Styles: c.Styles{
		Text:      func(v string) string { return v },
		TextLight: func(v string) string { return v },
		TextLabel: func(v string) string { return v },
		TextBold:  func(v string) string { return v },
		TextLine:  func(v string) string { return v },
		TextPrice: func(percent float64, text string) string { return text },
		Tag:       func(v string) string { return v },
	}}}

	It("keeps the full grouped cost even when the current value is shorter", func() {
		ctx := ctxFixture
		ctx.Reference.Styles.ThousandsSeparator = ","
		m := NewModel(ctx)
		m.Update(tea.WindowSizeMsg{Width: 120})
		m.Update(SetSummaryMsg(asset.PositionSummary{
			Value: 1234, Cost: 7453823, DayChange: c.PositionChange{Amount: -1100, Percent: -12},
		}))
		output := removeFormatting(m.View())
		Expect(output).To(ContainSubstring("↓ -1,100.00 (-12.00%)"))
		Expect(output).To(ContainSubstring("Value: 1,234.00"))
		Expect(output).To(ContainSubstring("Cost: 7,453,823.00"))
	})

	It("keeps both grouped changes inside the two-line header on narrow terminals", func() {
		ctx := ctxFixture
		ctx.Reference.Styles.ThousandsSeparator = ","
		m := NewModel(ctx)
		m.Update(SetSummaryMsg(asset.PositionSummary{
			DayChange:   c.PositionChange{Amount: -1234567890, Percent: -12},
			TotalChange: c.PositionChange{Amount: 9876543210, Percent: 12345},
		}))
		output := removeFormatting(m.View())
		lines := strings.Split(output, "\n")
		Expect(lines).To(HaveLen(2))
		for _, line := range lines {
			Expect(len([]rune(line))).To(BeNumerically("<=", 80))
		}
		Expect(output).To(ContainSubstring("↓ -1,234,567,890.00 (-12.00%)"))
		Expect(output).To(ContainSubstring("↑ 9,876,543,210.00 (12,345.00%)"))
	})

	When("the change is positive", func() {
		It("should render a summary with up arrow", func() {
			m := NewModel(ctxFixture)
			m, _ = m.Update(tea.WindowSizeMsg{Width: 120})
			m, _ = m.Update(SetSummaryMsg(asset.PositionSummary{
				Value: 10000,
				Cost:  1000,
				DayChange: c.PositionChange{
					Amount:  100.0,
					Percent: 10.0,
				},
				TotalChange: c.PositionChange{
					Amount:  9000,
					Percent: 1000.0,
				},
			}))
			Expect(removeFormatting(m.View())).To(Equal(strings.Join([]string{
				"Day Change: ↑ 100.00 (10.00%) • Change: ↑ 9000.00 (1000.00%)  • Value: 10000.00  • Cost: 1000.00  ",
				"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━",
			}, "\n")))
		})
	})

	When("the change is negative", func() {
		It("should render a summary with down arrow", func() {
			m := NewModel(ctxFixture)
			m, _ = m.Update(tea.WindowSizeMsg{Width: 120})
			m, _ = m.Update(SetSummaryMsg(asset.PositionSummary{
				Value: 1000,
				Cost:  10000,
				DayChange: c.PositionChange{
					Amount:  -100.0,
					Percent: -10.0,
				},
				TotalChange: c.PositionChange{
					Amount:  -9000,
					Percent: -1000.0,
				},
			}))
			Expect(removeFormatting(m.View())).To(Equal(strings.Join([]string{
				"Day Change: ↓ -100.00 (-10.00%) • Change: ↓ -9000.00 (-1000.00%)  • Value: 1000.00  • Cost: 10000.00",
				"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━",
			}, "\n")))
		})
	})

	When("no quotes are set", func() {
		It("should render an empty summary", func() {
			m := NewModel(ctxFixture)
			Expect(removeFormatting(m.View())).To(Equal(strings.Join([]string{
				"Day Change: 0.00 (0.00%) • Change: 0.00 (0.00%)  • Value: 0.00  • Cost: 0.00 ",
				"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━",
			}, "\n")))
		})
	})

	When("the window width is less than the minimum", func() {
		It("should render an empty summary", func() {
			m := NewModel(ctxFixture)
			m, _ = m.Update(tea.WindowSizeMsg{Width: 10})
			Expect(m.View()).To(Equal(""))
		})
	})
})
