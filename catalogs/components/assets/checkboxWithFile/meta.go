package checkboxwithfile

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
// This structure will be used to automatically
// generate a JSON Schema for documentation or external purposes
type Meta struct {
	DefaultValue  bool   `json:"defaultValue"`
	ID            string `json:"id"`
	IsEnabled     bool   `json:"isEnabled"`
	Required      bool   `json:"required"`
	SelectedValue bool   `json:"selectedValue"`
	TitleWithFile struct {
		Meta struct {
			Base64PdfFile string  `json:"base64PdfFile"`
			LinkColor     *string `json:"linkColor"`
			LinkText      string  `json:"linkText"`
			Text          string  `json:"text"`
			TextAlignment string  `json:"textAlignment"`
			TextColor     string  `json:"textColor"`
			TextSize      *int    `json:"textSize"`
			WeightFont    string  `json:"weightFont"`
			FileName      string  `json:"fileName"`
		} `json:"meta"`
	} `json:"titleWithFile"`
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
