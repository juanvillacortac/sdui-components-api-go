package verticalspacer

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type VerticalSpacerTemplateMeta = struct {
	Height int `json:"height" yaml:"height"`
}

type VerticalSpacerTemplate struct {
	ID   string                     `json:"id" yaml:"id"`
	Meta VerticalSpacerTemplateMeta `json:"meta" yaml:"meta"`
	Type string                     `json:"type" yaml:"type"`
}

func (verticalspacer VerticalSpacerTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(verticalspacer)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewVerticalSpacerTemplateFromMap(data map[string]any) VerticalSpacerTemplate {
	var verticalspacer VerticalSpacerTemplate
	if err := dynpages.UnmarshalMap(data, &verticalspacer); err != nil {
		return VerticalSpacerTemplate{}
	}
	return verticalspacer
}
