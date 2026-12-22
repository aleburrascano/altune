package find

type Query struct {
	text string
}

func NewQuery(text string) (Query, error) {
	return Query{}, nil
}

func (q Query) Text() string { return q.text }
