package util

import (
	"errors"
	"sync"
	"time"
)

const (
	workerIDBits  = 5
	sequenceBits  = 12
	maxWorkerID   = -1 ^ (-1 << workerIDBits)
	maxSequence   = -1 ^ (-1 << sequenceBits)
	timeShift     = workerIDBits + sequenceBits
	workerIDShift = sequenceBits
	twepoch       = 1704067200000
)

type Snowflake struct {
	mu        sync.Mutex
	timestamp int64
	workerID  int64
	sequence  int64
}

func NewSnowflake(workerID int64) (*Snowflake, error) {
	if workerID < 0 || workerID > maxWorkerID {
		return nil, errors.New("worker ID超出范围")
	}
	return &Snowflake{
		workerID: workerID,
	}, nil
}

func (s *Snowflake) Generate() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli()

	if s.timestamp == now {
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			for now <= s.timestamp {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		s.sequence = 0
	}

	s.timestamp = now

	id := (now-twepoch)<<timeShift | (s.workerID << workerIDShift) | s.sequence
	return id
}

var GlobalSnowflake *Snowflake

func InitSnowflake(workerID int64) error {
	var err error
	GlobalSnowflake, err = NewSnowflake(workerID)
	return err
}
