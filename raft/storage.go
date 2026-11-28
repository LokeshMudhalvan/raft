package raft

type Storage interface {
	Set()
	Get()
}
