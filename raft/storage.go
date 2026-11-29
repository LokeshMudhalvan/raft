package raft

type Storage interface {
	Set(data []byte, isDelete bool) error
	Get() ([]byte, error)
}
