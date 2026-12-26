package history

const RingSize = 100

type Query struct {
	raw  string
	norm string
}

func NewQuery(string) (Query, error) {
	return Query{}, nil
}

func (q Query) Raw() string { return q.raw }

func (q Query) Norm() string { return q.norm }
