package models

type HookEvent struct {
	AgentID   string                 `json:"agentId"`
	EventType string                 `json:"eventType"`
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

type HookConfig struct {
	EventType   string `json:"eventType"`
	DisplayName string `json:"displayName"`
	Enabled     bool   `json:"enabled"`
	SoundFile   string `json:"soundFile"`
}

type SoundInfo struct {
	Name    string `json:"name"`
	Bundled bool   `json:"bundled"`
}

var DefaultHookConfigs = []HookConfig{
	{EventType: "tool_use", DisplayName: "Tool Use", Enabled: true, SoundFile: ""},
	{EventType: "tool_result", DisplayName: "Tool Result", Enabled: true, SoundFile: ""},
	{EventType: "tool_failure", DisplayName: "Tool Failure", Enabled: true, SoundFile: ""},
	{EventType: "thinking_start", DisplayName: "Thinking Start", Enabled: true, SoundFile: ""},
	{EventType: "thinking_end", DisplayName: "Thinking End", Enabled: true, SoundFile: ""},
	{EventType: "permission_request", DisplayName: "Permission Request", Enabled: true, SoundFile: ""},
	{EventType: "notification", DisplayName: "Notification", Enabled: true, SoundFile: ""},
	{EventType: "session_start", DisplayName: "Session Start", Enabled: true, SoundFile: ""},
	{EventType: "session_end", DisplayName: "Session End", Enabled: true, SoundFile: ""},
	{EventType: "subagent_complete", DisplayName: "Subagent Complete", Enabled: true, SoundFile: ""},
	{EventType: "compact_start", DisplayName: "Compact Start", Enabled: true, SoundFile: ""},
}
