package find

type Ranked struct {
	Query   Query
	Results []Result
}

func Rank(copies Copies) Ranked {
	return Ranked{}
}
