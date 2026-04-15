package mocks

type MockAuthService struct {
	RegisterFunc func(login, password string) (string, error)
	LoginFunc    func(login, password string) (string, error)
}

func (m *MockAuthService) Register(login, password string) (string, error) {
	if m.RegisterFunc != nil {
		return m.RegisterFunc(login, password)
	}
	return "", nil
}

func (m *MockAuthService) Login(login, password string) (string, error) {
	if m.LoginFunc != nil {
		return m.LoginFunc(login, password)
	}
	return "", nil
}
