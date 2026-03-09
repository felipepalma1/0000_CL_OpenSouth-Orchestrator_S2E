package operator 

import (
	"encoding/json"
	"fmt"
	"bytes"
	"net/http"
	"orchestrator/model"
)

type Client struct {
	BaseURL string
}

func (c *Client) Send (rq model.Request) (result map[string] any, e error) {
	
	var llmresponse map[string] any

	jd, e := json.Marshal(rq)

	if e != nil {
		return nil, fmt.Errorf("something just happened...%w\n\n", e)
	}

	rs, e := http.Post(c.BaseURL+"/api/chat", "application/json", bytes.NewBuffer(jd))

	if e != nil {
		return nil, fmt.Errorf("something just happened...%w\n\n", e)
	}

	defer func() {
		if ed := rs.Body.Close(); ed != nil {
			fmt.Printf("warning: failed to close response body %v\n", ed)
		}
	}()

	d := json.NewDecoder(rs.Body)

	e = d.Decode(&llmresponse)

	if e != nil {
		return nil, fmt.Errorf("something just happened...%w\n\n", e)
	}

	return llmresponse, nil
}
