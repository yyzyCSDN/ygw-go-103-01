package alarm

type Severity int

const (
	SeverityInfo Severity = iota
	SeverityWarning
	SeverityCritical
	SeverityFatal
)

func (s Severity) String() string {
	switch s {
	case SeverityInfo:
		return "info"
	case SeverityWarning:
		return "warning"
	case SeverityCritical:
		return "critical"
	case SeverityFatal:
		return "fatal"
	default:
		return "unknown"
	}
}

type Alarm struct {
	ID       string   `json:"id"`
	Unit     string   `json:"unit"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Active   bool     `json:"active"`
	Count    int      `json:"count"`
}
