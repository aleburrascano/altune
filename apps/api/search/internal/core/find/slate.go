package find

const SectionSize = 10

type Section struct {
	Kind    Kind
	Results []Result
	HasMore bool
}

type Slate struct {
	Query    Query
	Top      *Result
	Sections []Section
}

func NewSlate(ranked Ranked) Slate {
	return Slate{}
}
