package main

import (
	"os"
	"fmt"
	"orchestrator/operator"
	"orchestrator/model"
	"encoding/json"
	"log"
)

func main() {

	c := &operator.Client {
		BaseURL: "http://0.0.0.0:11434",
	}

	var tool model.Tool

	// Read the Tools Definition
	f, e := os.ReadFile("tool-definition/fetch_data.json")

	if e != nil {
		fmt.Printf("Contract tool definition incorrectly processed: %v\n\n", e)
		return
	}

	if e := json.Unmarshal(f, &tool); e != nil {
		log.Fatalf("something just happened...%v\n\n", e)
	}

	fmt.Println("Tool contract definition correctly processed\n\n", f, "\n\n")
	
	llmrequest := model.Request {
		Model: "granite4:1b",
		Stream: false,
		Messages: []model.Message{
			{Role: "user", Content: "use the tool fetch_data"},
		},
		Tools: []model.Tool{tool},
	}

	llmresponse, e := c.Send(llmrequest)
	
	if e != nil {
		log.Fatalf("something just happened: %v\n\n", e)
	}

	fmt.Printf("response: %+v\n\n", llmresponse)


}
