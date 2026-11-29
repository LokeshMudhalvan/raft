package raft

import (
	"math/rand/v2"
	"time"
)

// randomizedElectionTimeout computes election timeout value as a random number in the range [T, 2T],
// where T is the minimum timeout value.
//
// Parameters:
//
//	timeout: refers to minimum election time in ms
func randomizedElectionTimeout(timeout int64) time.Duration {
	t := rand.Int64N(timeout+1) + timeout
	return time.Duration(t) * time.Millisecond
}
