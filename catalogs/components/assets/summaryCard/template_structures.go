package summarycard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type SummaryCardTemplateSummaryCard = struct {
	Footer  SummaryCardTemplateSummaryCardFooter  `json:"footer" yaml:"footer"`
	Summary SummaryCardTemplateSummaryCardSummary `json:"summary" yaml:"summary"`
	Title   SummaryCardTemplateSummaryCardTitle   `json:"title" yaml:"title"`
}

type SummaryCardTemplateSummaryCardFooter = struct {
	Description SummaryCardTemplateSummaryCardFooterDescription `json:"description" yaml:"description"`
	Title       SummaryCardTemplateSummaryCardFooterTitle       `json:"title" yaml:"title"`
}

type SummaryCardTemplateSummaryCardFooterDescription = any

type SummaryCardTemplateSummaryCardFooterTitle = any

type SummaryCardTemplateSummaryCardSummary = struct {
	Account SummaryCardTemplateSummaryCardSummaryAccount `json:"account" yaml:"account"`
	Content []any                                        `json:"content" yaml:"content"`
}

type SummaryCardTemplateSummaryCardSummaryAccount = struct {
	AccountDetail SummaryCardTemplateSummaryCardSummaryAccountAccountDetail `json:"accountDetail" yaml:"accountDetail"`
	AccountName   SummaryCardTemplateSummaryCardSummaryAccountAccountName   `json:"accountName" yaml:"accountName"`
	Icon          SummaryCardTemplateSummaryCardSummaryAccountIcon          `json:"icon" yaml:"icon"`
	Title         SummaryCardTemplateSummaryCardSummaryAccountTitle         `json:"title" yaml:"title"`
}

type SummaryCardTemplateSummaryCardSummaryAccountAccountDetail = any

type SummaryCardTemplateSummaryCardSummaryAccountAccountName = any

type SummaryCardTemplateSummaryCardSummaryAccountIcon = struct {
	Meta SummaryCardTemplateSummaryCardSummaryAccountIconMeta `json:"meta" yaml:"meta"`
}

type SummaryCardTemplateSummaryCardSummaryAccountIconMeta = struct {
	Icon string `json:"icon" yaml:"icon"`
}

type SummaryCardTemplateSummaryCardSummaryAccountTitle = any

type SummaryCardTemplateSummaryCardTitle = any

type SummaryCardTemplate struct {
	ID          string                         `json:"id" yaml:"id"`
	SummaryCard SummaryCardTemplateSummaryCard `json:"summaryCard" yaml:"summaryCard"`
	Type        string                         `json:"type" yaml:"type"`
}

func (summarycard SummaryCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(summarycard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewSummaryCardTemplateFromMap(data map[string]any) SummaryCardTemplate {
	var summarycard SummaryCardTemplate
	if err := dynpages.UnmarshalMap(data, &summarycard); err != nil {
		return SummaryCardTemplate{}
	}
	return summarycard
}
