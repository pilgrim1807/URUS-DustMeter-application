package phabricator

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

type Differential service

type RevisionComment struct {
	PHID string
}

func (c *Differential) CreateRevisionComment(ctx context.Context, revisionPHID, body string) (*RevisionComment, error) {

	req, err := c.client.newEditorRequest("differential.revision.edit", &editorRequest{
		ObjectIdentifier: revisionPHID,
		Transcations: []map[string]string{{
			"type":  "comment",
			"value": body,
		}},
	})
	if err != nil {
		return nil, err
	}

	aer := editorResult{}
	if err := c.client.Do(ctx, req, &aer); err != nil {
		return nil, err
	}

	if len(aer.Transactions) != 1 {
		return nil, fmt.Errorf("invalid transcations response: %v", aer.Transactions)
	}

	return &RevisionComment{PHID: aer.Transactions[0].PHID}, nil
}

func (c *Differential) GetRawDiff(ctx context.Context, id int) (string, error) {

	req, err := c.client.newRequest("POST", "differential.getrawdiff", url.Values{
		"diffID": {strconv.Itoa(id)},
	})
	if err != nil {
		return "", err
	}

	var diff string
	if err := c.client.Do(ctx, req, &diff); err != nil {
		return diff, err
	}

	return diff, nil
}

func (c *Differential) GetCommitMessage(ctx context.Context, id int) (string, error) {
	req, err := c.client.newRequest("POST", "differential.getcommitmessage", url.Values{
		"revision_id": {strconv.Itoa(id)},
	})
	if err != nil {
		return "", err
	}

	var commitMsg string
	if err := c.client.Do(ctx, req, &commitMsg); err != nil {
		return commitMsg, err
	}

	return commitMsg, nil
}
