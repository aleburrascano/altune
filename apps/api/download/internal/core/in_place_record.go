package core

type InPlaceRecord struct {
	AudioRef           AudioRef
	Generation         int
	Verdict            string
	Basis              string
	Score              float64
	BitErrorRate       float64
	Grade              string
	UserUploadMismatch bool
	MayLower           bool
}

const previewVerdict = "preview"

func (r InPlaceRecord) DropsScore() bool { return r.Verdict == previewVerdict }
