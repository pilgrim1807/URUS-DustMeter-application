package testing_with_gomock

func someConsumer(dep SomeDependency) (int, error) {
	return dep.DoStuff("stuff!")
}
