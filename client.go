package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func (c *Client) startPolling(cmd StartCommand) {
	c.mu.Lock()
	if _, exists := c.tasks[cmd.ID]; exists {
		c.mu.Unlock()
		return
	}

	task := &PollingTask{
		cancel: make(chan bool),
		done:   make(chan bool),
	}
	c.tasks[cmd.ID] = task
	c.mu.Unlock()

	go func() {
		ticker := time.NewTicker(time.Duration(cmd.IntervalMs) * time.Millisecond)
		defer ticker.Stop()
		defer close(task.done)

		for {
			select {
			case <-task.cancel:
				return
			case <-ticker.C:
				c.executeRequest(cmd)
			}
		}
	}()
}

func (c *Client) stopPolling(id string) {
	c.mu.Lock()
	task, exists := c.tasks[id]
	if !exists {
		c.mu.Unlock()
		return
	}
	delete(c.tasks, id)
	c.mu.Unlock()

	close(task.cancel)
	<-task.done
}

func (c *Client) executeRequest(cmd StartCommand) {
	var bodyReader io.Reader
	if cmd.Body != "" {
		bodyReader = bytes.NewBufferString(cmd.Body)
	}

	req, err := http.NewRequest(cmd.Method, cmd.URL, bodyReader)
	if err != nil {
		c.sendResponse(Response{
			ID:    cmd.ID,
			Error: fmt.Sprintf("Failed to create request: %v", err),
		})
		return
	}

	for key, value := range cmd.Headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		c.sendResponse(Response{
			ID:    cmd.ID,
			Error: fmt.Sprintf("Request failed: %v", err),
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.sendResponse(Response{
			ID:         cmd.ID,
			StatusCode: resp.StatusCode,
			Error:      fmt.Sprintf("Failed to read response body: %v", err),
		})
		return
	}

	headers := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	c.sendResponse(Response{
		ID:         cmd.ID,
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       string(body),
	})
}

func (c *Client) sendResponse(resp Response) {
	c.mu.Lock()
	defer c.mu.Unlock()

	err := c.conn.WriteJSON(resp)
	if err != nil {
		log.Printf("Failed to send response: %v", err)
	}
}

func (c *Client) stopAllTasks() {
	c.mu.Lock()
	tasks := make(map[string]*PollingTask)
	for id, task := range c.tasks {
		tasks[id] = task
	}
	c.tasks = make(map[string]*PollingTask)
	c.mu.Unlock()

	for _, task := range tasks {
		close(task.cancel)
		<-task.done
	}
}
