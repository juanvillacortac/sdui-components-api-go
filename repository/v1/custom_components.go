package repositoryv1

type CustomComponentsRepository interface {
	CreateCustomComponent(orgId string, data CreateCustomComponentData) (*CustomComponent, error)
	GetCustomComponent(orgId, componentKey string) (*CustomComponent, error)
	ListCustomComponentsByOrganization(orgId string) ([]CustomComponent, error)
	UpdateCustomComponent(orgId string, data UpdateCustomComponentData) (*CustomComponent, error)
	DeleteCustomComponent(orgId, componentKey string) (bool, error)
}
