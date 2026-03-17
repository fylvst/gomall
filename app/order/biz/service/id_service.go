package service

type IDGenerator interface {
	NextID() int64
}
