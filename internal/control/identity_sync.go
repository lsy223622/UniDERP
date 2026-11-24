package control

import (
	"context"
	"sync"
	"time"
)

func identityRetryDelay(failures int) time.Duration {
	if failures > 6 {
		return time.Hour
	}
	d := time.Minute * time.Duration(1<<max(failures, 0))
	if d > time.Hour {
		return time.Hour
	}
	return d
}

func (s *Store) RunIdentitySync(ctx context.Context) error {
	type result struct {
		id  string
		err error
	}
	type schedule struct {
		next     time.Time
		failures int
		busy     bool
	}
	jobs := make(chan string)
	results := make(chan result, 4)
	workerCtx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	for i := 0; i < 4; i++ {
		workers.Go(func() {
			for {
				select {
				case <-workerCtx.Done():
					return
				case id := <-jobs:
					err := s.RefreshIdentity(workerCtx, id)
					select {
					case results <- result{id, err}:
					case <-workerCtx.Done():
						return
					}
				}
			}
		})
	}
	defer func() { cancel(); workers.Wait() }()
	states := make(map[string]schedule)
	poll := func() error {
		rows, err := s.db.QueryContext(ctx, `SELECT t.id,coalesce(i.last_success,0) FROM tailnets t JOIN credentials c ON c.tailnet_id=t.id JOIN users u ON u.id=t.owner_id LEFT JOIN identity_snapshots i ON i.tailnet_id=t.id WHERE t.enabled=1 AND u.enabled=1 AND c.status!='missing' ORDER BY t.id`)
		if err != nil {
			return err
		}
		type target struct {
			id   string
			last int64
		}
		var targets []target
		for rows.Next() {
			var item target
			if err := rows.Scan(&item.id, &item.last); err != nil {
				rows.Close()
				return err
			}
			targets = append(targets, item)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		active := make(map[string]bool, len(targets))
		for _, item := range targets {
			active[item.id] = true
			state, ok := states[item.id]
			if !ok {
				state.next = time.Unix(item.last, 0).Add(time.Minute)
			}
			if !state.busy && !s.now().Before(state.next) {
				select {
				case jobs <- item.id:
					state.busy = true
				default:
				}
			}
			states[item.id] = state
		}
		for id, state := range states {
			if !active[id] && !state.busy {
				delete(states, id)
			}
		}
		return s.refreshExpiryEvents(ctx)
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	pollFailures := 0
	nextPoll := time.Time{}
	runPoll := func() bool {
		if !nextPoll.IsZero() && s.now().Before(nextPoll) {
			return true
		}
		if err := poll(); err != nil {
			if ctx.Err() != nil {
				return false
			}
			pollFailures++
			backoff := min(time.Duration(pollFailures)*time.Second, 30*time.Second)
			nextPoll = s.now().Add(backoff)
			return true
		}
		pollFailures = 0
		nextPoll = time.Time{}
		return true
	}
	if !runPoll() {
		return nil
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case r := <-results:
			state := states[r.id]
			state.busy = false
			if r.err != nil {
				state.failures++
			} else {
				state.failures = 0
			}
			state.next = s.now().Add(identityRetryDelay(state.failures))
			states[r.id] = state
		case <-ticker.C:
			if !runPoll() {
				return nil
			}
		}
	}
}
