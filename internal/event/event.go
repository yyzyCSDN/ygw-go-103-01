package event

const (
	TypeBatchStarted   = "batch.started"
	TypeBatchPaused    = "batch.paused"
	TypeBatchResumed   = "batch.resumed"
	TypeStepStarted    = "step.started"
	TypeStepCompleted  = "step.completed"
	TypeStepFailed     = "step.failed"
	TypeHoldConfirmed  = "hold.confirmed"
	TypeSterilizeDone  = "sterilize.done"
	TypeAlarmRaised    = "alarm.raised"
	TypeBatchCompleted = "batch.completed"
	TypeLocalSampling  = "local.sampling"
	TypeUnloadBlocked  = "unload.blocked"
	TypeRecovered      = "state.recovered"
)

type Event struct {
	Type    string
	BatchID string
	Unit    string
	Step    string
	Message string
	Code    int
}
