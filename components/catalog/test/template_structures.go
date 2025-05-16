package test

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TestTemplate struct {
	Text string `json:"text" yaml:"text"`
	Type string `json:"type" yaml:"type"`
}

func (test TestTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(test)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewTestTemplateFromMap(data map[string]any) TestTemplate {
	var test TestTemplate
	if err := dynpages.UnmarshalMap(data, &test); err != nil {
		return TestTemplate{}
	}
	return test
}
