package header

import "fmt"

type Item struct {
	ID, Body string
}

type Validator interface {
	Validate(Item) error
}

type Store interface {
	Commit(Item) error
	Last() string
}

type MemStore struct {
	last string
	log  []Item
}

func (s *MemStore) Commit(it Item) error {
	s.last = it.ID
	s.log = append(s.log, it)
	return nil
}

func (s *MemStore) Last() string { return s.last }

type BodyValidator struct{}

func (BodyValidator) Validate(it Item) error {
	if it.Body == "" {
		return fmt.Errorf("empty Header body")
	}
	if it.ID == "" {
		return fmt.Errorf("empty Header id")
	}
	return nil
}

// ApplyValidated 煤气总管阀组侧注记：开度目标超上限等校验失败时，
// 此前 _ = v.Validate(it) 吞掉 err 仍 Commit 写指令表；现拦截 err 并上浮，不落指令表。
func ApplyValidated(v Validator, s Store, it Item) error {
	if err := v.Validate(it); err != nil {
		return fmt.Errorf("gasheader valve-group: %w", err)
	}
	return s.Commit(it)
}
