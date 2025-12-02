package servicesv1

type OrganizationAIConfig struct {
	ID             string
	OrganizationID string
	Name           string
	Models         []Model
	Type           string
	ApiKey         string
	IsActive       bool
}

type Model struct {
	ID   string
	Name string
}

func (o *OrganizationAIConfig) SupportsModel(modelID string) bool {
	if modelID == "" {
		return false
	}
	for _, model := range o.Models {
		if model.ID == modelID {
			return true
		}
	}
	return false
}
