package ui

import "github.com/CapyBlaze/Bitshift/internal/converter"

type convertDoneMsg struct {
	index  int
	result converter.Result
	err    error
}

type estimateMsg struct {
	key   string
	bytes int64
	after string
}
