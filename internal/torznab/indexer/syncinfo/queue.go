package torznab_indexer_syncinfo

import (
	"sync"
	"time"

	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/job/job_queue"
)

type JobData struct {
	SId string `json:"sid"`
}

var queue = job_queue.NewMemoryJobQueue(job_queue.JobQueueConfig[JobData]{
	DebounceTime: 5 * time.Minute,
	GetKey: func(item *JobData) string {
		return item.SId
	},
	Disabled: !config.Feature.HasTorz() || !config.Feature.HasVault(),
})

// feedSIds holds queued sids found in a feed. The queue keeps one item per
// sid, so the origin lives beside it and survives a later request for it.
var feedSIds sync.Map

func QueueJob(sid string) {
	_ = queue.Queue(JobData{SId: sid})
}

// QueueFeedJob queues a sid found in a feed: feed-only indexers search it too.
func QueueFeedJob(sid string) {
	if queue.IsDisabled() {
		return
	}
	feedSIds.Store(sid, struct{}{})
	QueueJob(sid)
}
