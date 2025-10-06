package testing_with_gomock

// SomeDependency ...
type SomeDependency interface {
	DoStuff(string) (int, error)
}
