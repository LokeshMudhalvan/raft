package raft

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
	// Storage used to persist the persistent state
	storage Storage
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

func NewServer(id string, peers []string, storage Storage, transport Transport) *Server {
	return &Server{
		id:              id,
		peers:           peers,
		persistentState: &persistentServerState{},
		volatileState:   &volatileServerState{},
		leaderState:     &leaderVolatileState{},
		transport:       transport,
		storage:         storage,
	}
}
