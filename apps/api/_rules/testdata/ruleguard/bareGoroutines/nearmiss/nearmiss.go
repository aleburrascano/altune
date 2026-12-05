package nearmiss

func Run(work func()) {
	defer work()
	work()
}
