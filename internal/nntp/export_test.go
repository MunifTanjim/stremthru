package nntp

// ReleaseAcquired releases conns as AcquireFirst does for the connections
// acquired after the first one.
func ReleaseAcquired(conns ...*PooledConnection) {
	results := make(chan acquireResult, len(conns))
	for _, conn := range conns {
		results <- acquireResult{conn: conn}
	}
	releaseAcquired(results, len(conns))
}
