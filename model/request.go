package model

type Request struct {

	Model	 string		`json:"model"`
	Stream	 bool		`json:"stream"`
	Options	 Options 	`json:"options"`
	Messages []Message	`json:"messages"`
	Tools	 []Tool		`json:"tools,omitempty"`
}

type Tool struct {
	Type		string	`json:"type"`
	Function	ToolDefinition	`json:"function"`
}

type ToolDefinition struct {
	Name 		string	`json:"name"`
	Description	string	`json:"description"`
	Parameters	map[string]interface{} `json:"parameters"`
}

type Options struct {
	Temperature float64 `json:"temperature"`
}

type ToolCall struct {
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name string `json:"name"`
	Arguments string `json:"arguments"`
}

type Message struct {
	Role string `json:"role"`
	Content string `json:"content"`
	ToolCalls	[]ToolCall `json:"tool_calls,omitempty"`
}
