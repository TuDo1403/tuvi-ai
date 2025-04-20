package agent

import (
	"context"

	"github.com/openai/openai-go"
)

type Agent struct {
	role          string
	tools         []any
	streamCh      chan string
	shouldStream  bool
	model         string
	vectorStoreId string

	client *openai.Client
	ctx    context.Context
}
