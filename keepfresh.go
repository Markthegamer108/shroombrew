package main

import (
	"sync"
	"time"
)

// kept holds one costly answer that is the same for every console (the sorted
// title list, the welcome page's lists). For keptFresh it is used as it is;
// after that the next request still gets it at once while a new one is made in
// the background, and only an answer older than keptOldest makes a console
// wait. Whoever gets the value must not change it.
type kept[T any] struct {
	mu      sync.Mutex
	value   T
	made    time.Time
	running bool
}

const (
	keptFresh  = 5 * time.Minute
	keptOldest = 2 * time.Hour
)

func (k *kept[T]) get(build func() T) T {
	k.mu.Lock()
	defer k.mu.Unlock()
	age := time.Since(k.made)
	if k.made.IsZero() || age > keptOldest {
		k.value, k.made = build(), time.Now()
		return k.value
	}
	if age > keptFresh && !k.running {
		k.running = true
		go func() {
			defer func() {
				k.mu.Lock()
				k.running = false
				k.mu.Unlock()
			}()
			v := build()
			k.mu.Lock()
			k.value, k.made = v, time.Now()
			k.mu.Unlock()
		}()
	}
	return k.value
}

// keepWarm makes those answers right after a start, when reading them from a
// cold disk can take ten seconds, and renews them before they get too old,
// so no console ever waits for them.
func (s *storefront) keepWarm() {
	for {
		s.classicTitles()
		for _, region := range []string{"US", "EU", "JP", "KR"} {
			s.welcomeLists(region)
		}
		time.Sleep(keptOldest / 4)
	}
}
