package raft

import "time"

const (
	Follower ServerState = iota
	Candidate
	Leader
	// DefaultElectionTimeout represents the default minimum election timeout
	DefaultElectionTimeout int64 = 150
)

type ServerState int

type LogEntry struct {
	Command any
	Term    uint64
}

type Server struct {
	// Unique ID per server
	id string
	// Server state that is persisted
	persistentState *persistentServerState
	// Server state which is not persisted
	volatileState *volatileServerState
	// leaderState is specific to the leader. The leaderState is nil if the server is not a leader
	leaderState *leaderVolatileState
	// IDs of all peer servers in the raft cluster
	peers []string
	// Transport server exposed by raft server
	transport Transport
	// logStorage used to persist the log entries
	logStorage Storage
	// stateStorage used to persist the persistent state
	stateStorage Storage
	// Current server state: leader, candidate or follower
	state ServerState
	// Duration without a heartbeat to turn into a candidate
	electionTimeout time.Duration
}

type persistentServerState struct {
	// Current term the raft server is in
	currentTerm uint64
	// The ID of the server voted for
	votedFor string
	// All logs sent to the raft server
	log []LogEntry
}

type volatileServerState struct {
	commitIndex uint64
	lastApplied uint64
}

type leaderVolatileState struct {
	nextIndex  []uint64
	matchIndex []uint64
}

type ServerOption func(*Server)

// WithMinimumElectionTimeout allows to pass in the minimum value for the election timeout.
// Computed election timeout value is a random number in the range [T, 2T], where T is the minimum timeout value.
//
// Parameters:
//
//	timeout: refers to minimum election time in ms
func WithMinimumElectionTimeout(timeout int64) ServerOption {
	return func(s *Server) {
		s.electionTimeout = randomizedElectionTimeout(timeout)
	}
}

// TODO: restore persistent state from storage
func NewServer(
	id string,
	peers []string,
	logStorage Storage,
	stateStorage Storage,
	transport Transport,
	opts ...ServerOption,
) *Server {
	s := &Server{
		id:              id,
		peers:           peers,
		persistentState: &persistentServerState{},
		volatileState:   &volatileServerState{},
		transport:       transport,
		stateStorage:    stateStorage,
		logStorage:      logStorage,
		state:           Follower,
		electionTimeout: randomizedElectionTimeout(DefaultElectionTimeout),
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}
