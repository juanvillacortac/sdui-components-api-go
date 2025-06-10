package checkboxwithfile

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CheckboxWithFileTemplate struct {
	DefaultValue  bool   `json:"defaultValue"`
	ID            string `json:"id"`
	IsEnabled     bool   `json:"isEnabled"`
	Required      bool   `json:"required"`
	SelectedValue bool   `json:"selectedValue"`
	TitleWithFile struct {
		Meta struct {
			Base64PdfFile string `json:"base64PdfFile"`
			LinkColor     string `json:"linkColor,omitempty"`
			LinkText      string `json:"linkText"`
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
			FileName      string `json:"fileName"`
		} `json:"meta"`
	} `json:"titleWithFile"`
	Type string `json:"type"`
}

func (checkboxwithfile CheckboxWithFileTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(checkboxwithfile)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCheckboxWithFileTemplateFromMap(data map[string]any) CheckboxWithFileTemplate {
	var checkboxwithfile CheckboxWithFileTemplate
	if err := dynpages.UnmarshalMap(data, &checkboxwithfile); err != nil {
		return CheckboxWithFileTemplate{}
	}
	return checkboxwithfile
}
