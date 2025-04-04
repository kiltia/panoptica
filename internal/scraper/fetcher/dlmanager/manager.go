package dlmanager

import (
	"context"
	"sync"
	"time"
)

// Objects of this type are used in the "Crawl-Delay"
// handling when we do ethical crawling.
type DomainLockManager struct {
	locks map[string]*domainLock
	mu    *sync.Mutex
	ctx   context.Context
}

// Creates a new [DomainLockManager] instance.
func New(ctx context.Context) *DomainLockManager {
	return &DomainLockManager{
		locks: map[string]*domainLock{},
		mu:    &sync.Mutex{},
		ctx:   ctx,
	}
}

// This function enqueues a specified delay for a given domain and
// returns a notification channel.
//
// Callers can use this channel to wait until it is their turn to make
// a request, adhering to the ethical crawling guidelines. This
// function helps ensure that the crawler respects the "Crawl-Delay"
// directive from the website's robots.txt, which specifies the minimum
// amount of time between successive requests to the website.
func (dlm *DomainLockManager) WaitDelay(
	domain string,
	delay time.Duration,
) chan bool {
	dlm.mu.Lock()
	defer dlm.mu.Unlock()
	if _, ok := dlm.locks[domain]; !ok {
		dlm.locks[domain] = &domainLock{
			queue:      make(chan lockQueueElem),
			lastAccess: time.Now(),
		}

		// launch a managing goroutine for each domain, that asks for a delay
		go func() {
			for {
				select {
				case qe := <-dlm.locks[domain].queue:
					nextAcc := dlm.locks[domain].lastAccess.Add(qe.crawlDelay)
					select {
					case <-time.After(time.Until(nextAcc)):
						dlm.locks[domain].lastAccess = time.Now()
						qe.notifyCh <- true
						close(qe.notifyCh)
					case <-dlm.ctx.Done():
						qe.notifyCh <- false
						close(qe.notifyCh)
					}
				case <-dlm.ctx.Done():
					return
				}
			}
		}()
	}

	notifyCh := make(chan bool, 1)
	dlm.locks[domain].queue <- lockQueueElem{
		notifyCh:   notifyCh,
		crawlDelay: delay,
	}
	return notifyCh
}

// A data type for convenient domain access management.
type domainLock struct {
	queue      chan lockQueueElem
	lastAccess time.Time
}

type lockQueueElem struct {
	notifyCh   chan bool
	crawlDelay time.Duration
}
