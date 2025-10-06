package phabricator

import (
	"context"
	"net/url"
)

type Harbormaster service

type BuildStatus uint

const (
	StatusFailed BuildStatus = iota + 1
	StatusPassed
	StatusInWork
)

var statusText = map[BuildStatus]string{
	StatusFailed: "fail",
	StatusPassed: "pass",
	StatusInWork: "work",
}

func (c *Harbormaster) SendMessage(ctx context.Context, buildTargetPHID string, status BuildStatus) error {
	req, err := c.client.newRequest("POST", "harbormaster.sendmessage", url.Values{
		"buildTargetPHID": {buildTargetPHID},
		"type":            {statusText[status]},
	})
	if err != nil {
		return err
	}

	if err := c.client.Do(ctx, req, ""); err != nil {
		return err
	}

	return nil
}
