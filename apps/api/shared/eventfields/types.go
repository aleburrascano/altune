package eventfields

type valueKind int

const (
	kindBoolean valueKind = iota
	kindInteger
	kindNumber
	kindEnum
	kindID
	kindServerKey
	kindDiagnostic
	kindRows
)

type fieldSpec struct {
	Name      string
	Kind      valueKind
	Min       float64
	Max       float64
	Values    []string
	MaxLength int
	MaxRows   int
	Rows      []fieldSpec
}

const implicitIDMaxLength = 128

var implicitFields = []fieldSpec{
	{Name: "session_id", Kind: kindID, MaxLength: implicitIDMaxLength},
	{Name: "correlation_id", Kind: kindID, MaxLength: implicitIDMaxLength},
}
