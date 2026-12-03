package music

type DownloadProvenance string

const (
	ProvenanceVerified     DownloadProvenance = "verified"
	ProvenanceCorroborated DownloadProvenance = "corroborated"
	ProvenanceBestEffort   DownloadProvenance = "best_effort"
)

func (p DownloadProvenance) Valid() bool {
	switch p {
	case ProvenanceVerified, ProvenanceCorroborated, ProvenanceBestEffort:
		return true
	}
	return false
}
