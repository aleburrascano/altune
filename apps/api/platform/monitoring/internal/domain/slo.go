package domain

type SLO struct {
	Journey string
	Kind    string
	Target  float64
}

var (
	SearchAvailabilitySLO = SLO{Journey: "find music", Kind: "availability", Target: 0.995}
	PlayAvailabilitySLO   = SLO{Journey: "play a song", Kind: "availability", Target: 0.95}
	SignInAvailabilitySLO = SLO{Journey: "sign in", Kind: "availability", Target: 0.95}
)

func (s SLO) AlertKey() string {
	return "slo_fast_burn:" + s.Journey + "/" + s.Kind
}

type SLODefinition struct {
	Name    string
	Feature string
	Title   string
	Target  float64
}

func FeatureBurnKey(feature string) string {
	return "slo_burn." + feature
}
