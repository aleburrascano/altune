package find

import (
	"altune/api/search/internal/core/event"
)

const SectionSize = 10

type Section struct {
	Kind    Kind
	Results []Result
	HasMore bool
}

type Slate struct {
	ID       event.SearchID
	Query    Query
	Top      *Result
	Sections []Section
}

func (s Slate) Count() int {
	shown := 0
	if s.Top != nil {
		shown++
	}
	for _, section := range s.Sections {
		shown += len(section.Results)
	}
	return shown
}

func NewSlate(ranked Ranked) Slate {
	slate := Slate{Query: ranked.Query, Sections: []Section{}}
	if len(ranked.Results) == 0 {
		return slate
	}
	top := ranked.Results[0]
	slate.Top = &top
	at := map[Kind]int{}
	for _, result := range ranked.Results[1:] {
		i, ok := at[result.Kind]
		if !ok {
			i = len(slate.Sections)
			at[result.Kind] = i
			slate.Sections = append(slate.Sections, Section{Kind: result.Kind})
		}
		if len(slate.Sections[i].Results) == SectionSize {
			slate.Sections[i].HasMore = true
			continue
		}
		slate.Sections[i].Results = append(slate.Sections[i].Results, result)
	}
	return slate
}
