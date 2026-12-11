package eventfields

type Kind int

const (
	Boolean Kind = iota
	Integer
	Number
	Enum
	ID
	ServerKey
	Diagnostic
	Rows
)

type Field struct {
	Name      string
	Kind      Kind
	Min       float64
	Max       float64
	Values    []string
	MaxLength int
	MaxRows   int
	Rows      []Field
}

const implicitIDMaxLength = 128

var implicitFields = []Field{
	{Name: "session_id", Kind: ID, MaxLength: implicitIDMaxLength},
	{Name: "correlation_id", Kind: ID, MaxLength: implicitIDMaxLength},
}
