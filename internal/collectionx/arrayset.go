package collectionx

// ArraySet は配列で実装した集合だが, map で目的を達成できたので使わなかった

import (
	"sync"
)

// TODO: range で列挙できるようにしたい

type ArraySet[T comparable] struct {
	mu  sync.Mutex
	Arr []T
}

// Add 要素を追加
func (s *ArraySet[T]) Add(e T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.Arr {
		if x == e {
			return
		}
	}
	// なければ追加
	s.Arr = append(s.Arr, e)
}

func (s *ArraySet[T]) Del(e T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, x := range s.Arr {
		if x == e {
			// 見つかった場所を末尾の要素で上書きして長さをデクリメント
			s.Arr[i] = s.Arr[len(s.Arr)-1]
			s.Arr = s.Arr[:len(s.Arr)-1]
			return
		}
	}
}
