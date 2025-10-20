package main

import (
	"sync"

	"github.com/gorilla/websocket"
)

type StartCommand struct {
	Command    string            `json:"command"`
	ID         string            `json:"id"`
	URL        string            `json:"url"`
	Method     string            `json:"method"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	IntervalMs int               `json:"interval_ms"`
}

type StopCommand struct {
	Command string `json:"command"`
	ID      string `json:"id"`
}

type Response struct {
	ID         string            `json:"id"`
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	Error      string            `json:"error,omitempty"`
}

type PollingTask struct {
	cancel chan bool
	done   chan bool
}

type Client struct {
	conn  *websocket.Conn
	tasks map[string]*PollingTask
	mu    sync.Mutex
}
