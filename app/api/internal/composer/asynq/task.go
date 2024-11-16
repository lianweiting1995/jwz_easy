package asynq

import (
	"github.com/hibiken/asynq"
	"github.com/hibiken/asynqmon"
	"time"
)

type AsynqTask struct {
	inspector *asynq.Inspector
	pf        asynqmon.PayloadFormatter
}

type queueStateSnapshot struct {
	// Name of the queue.
	Queue string `json:"queue"`
	// Total number of bytes the queue and its tasks require to be stored in redis.
	MemoryUsage int64 `json:"memory_usage_bytes"`
	// Total number of tasks in the queue.
	Size int `json:"size"`
	// Totoal number of groups in the queue.
	Groups int `json:"groups"`
	// Latency of the queue in milliseconds.
	LatencyMillisec int64 `json:"latency_msec"`
	// Latency duration string for display purpose.
	DisplayLatency string `json:"display_latency"`

	// Number of tasks in each state.
	Active      int `json:"active"`
	Pending     int `json:"pending"`
	Aggregating int `json:"aggregating"`
	Scheduled   int `json:"scheduled"`
	Retry       int `json:"retry"`
	Archived    int `json:"archived"`
	Completed   int `json:"completed"`

	// Total number of tasks processed during the given date.
	// The number includes both succeeded and failed tasks.
	Processed int `json:"processed"`
	// Breakdown of processed tasks.
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
	// Paused indicates whether the queue is paused.
	// If true, tasks in the queue will not be processed.
	Paused bool `json:"paused"`
	// Time when this snapshot was taken.
	Timestamp time.Time `json:"timestamp"`
}

func toQueueStateSnapshot(info *asynq.QueueInfo) *queueStateSnapshot {
	return &queueStateSnapshot{
		Queue:           info.Queue,
		MemoryUsage:     info.MemoryUsage,
		Size:            info.Size,
		Groups:          info.Groups,
		LatencyMillisec: info.Latency.Milliseconds(),
		DisplayLatency:  info.Latency.Round(10 * time.Millisecond).String(),
		Active:          info.Active,
		Pending:         info.Pending,
		Aggregating:     info.Aggregating,
		Scheduled:       info.Scheduled,
		Retry:           info.Retry,
		Archived:        info.Archived,
		Completed:       info.Completed,
		Processed:       info.Processed,
		Succeeded:       info.Processed - info.Failed,
		Failed:          info.Failed,
		Paused:          info.Paused,
		Timestamp:       info.Timestamp,
	}
}

type baseTask struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Payload   string `json:"payload"`
	Queue     string `json:"queue"`
	MaxRetry  int    `json:"max_retry"`
	Retried   int    `json:"retried"`
	LastError string `json:"error_message"`
}

func NewTask(cfg *Config) (AsynqTask, error) {
	var err error
	if redisConnOpt == nil {
		redisConnOpt, err = makeRedisConnOpt(cfg)
	}

	return AsynqTask{
		inspector: asynq.NewInspector(redisConnOpt),
		pf:        asynqmon.DefaultPayloadFormatter,
	}, err
}

type pendingTask struct {
	*baseTask
}

func (t AsynqTask) PendingList(page, pageSize int, qname string) (payload map[string]interface{}, err error) {
	tasks, err := t.inspector.ListPendingTasks(qname, asynq.PageSize(pageSize), asynq.Page(page))
	if err != nil {
		return
	}
	qinfo, err := t.inspector.GetQueueInfo(qname)
	if err != nil {
		return
	}

	payload = make(map[string]interface{})
	if len(tasks) == 0 {
		// avoid nil for the tasks field in json output.
		payload["tasks"] = make([]*pendingTask, 0)
	} else {
		payload["tasks"] = toPendingTasks(tasks, t.pf)
	}
	payload["stats"] = toQueueStateSnapshot(qinfo)

	return
}

func toPendingTasks(in []*asynq.TaskInfo, pf asynqmon.PayloadFormatter) []*pendingTask {
	out := make([]*pendingTask, len(in))
	for i, ti := range in {
		out[i] = toPendingTask(ti, pf)
	}
	return out
}

func toPendingTask(ti *asynq.TaskInfo, pf asynqmon.PayloadFormatter) *pendingTask {
	base := &baseTask{
		ID:        ti.ID,
		Type:      ti.Type,
		Payload:   pf.FormatPayload(ti.Type, ti.Payload),
		Queue:     ti.Queue,
		MaxRetry:  ti.MaxRetry,
		Retried:   ti.Retried,
		LastError: ti.LastErr,
	}
	return &pendingTask{
		baseTask: base,
	}
}
