package probe

func Start(work func()) {
	go work()
}
