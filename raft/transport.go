package raft

type Transport interface {
	Listen() error
	Close()
}
