package constants

type ctxKey string

// CtxTraceID is the typed context key used to propagate per-operation trace IDs without collisions.
const CtxTraceID ctxKey = "traceID"

const (
	LogInstanceID string = "instanceID"
	LogTraceID    string = "traceID"
	LogError      string = "error"
	LogStatus     string = "status"

	LogStarted   string = "STARTED"
	LogCompleted string = "COMPLETED"
	LogSuccess   string = "SUCCESS"
	LogFailure   string = "FAILURE"
)
