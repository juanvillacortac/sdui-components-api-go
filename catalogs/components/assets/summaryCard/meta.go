package summarycard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
// This structure will be used to automatically
// generate a JSON Schema for documentation or external purposes

type IconMeta struct {
	Icon string `json:"icon"`
}

type AccountMeta struct {
	Icon          IconMeta            `json:"icon"`
	Title         dynpages.PageComponent `json:"title"`
	AccountName   dynpages.PageComponent `json:"accountName"`
	AccountDetail dynpages.PageComponent `json:"accountDetail"`
}

type ContentMeta struct {
	Title       dynpages.PageComponent `json:"title"`
	Description dynpages.PageComponent `json:"description"`
}

type SummaryMeta struct {
	Account AccountMeta   `json:"account"`
	Content []ContentMeta `json:"content"`
}

type Meta struct {
	ID       string              `json:"id"`
	Required bool                `json:"required"`
	Title    dynpages.PageComponent `json:"title"`
	Summary  SummaryMeta         `json:"summary"`
	Footer   ContentMeta         `json:"footer"`
}

func (meta Meta) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(meta)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewMetaFromMap(data map[string]any) Meta {
	var meta Meta
	if err := dynpages.UnmarshalMap(data, &meta); err != nil {
		return Meta{}
	}
	return meta
}
