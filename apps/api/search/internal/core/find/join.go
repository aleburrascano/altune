package find

type Copies struct {
	Query   Query
	Results []Result
}

func Join(answer Answer) Copies {
	return Copies{}
}
