# Claude Hook Listener
This project listens to different events from claude code and plays notification sound on the system (Ubuntu 25.04)
The different sounds are listed in public directory, use them.


## Project tools
- Wails corss platform App
- React for front-end 
- Typescript
- TailwindCSS

## Features
- Provides webhook endpoint to listen to different claude code events.
- Homepage shows current active hooks that has notification, and shows disabled UI/UX for non-enabled
- Can select custom sound for each event (also has default sound if not customized)
- App can run in background
- App can be minimized to system tray
- App can be added to autostart
- Custom file for error/warning logs - Keep it simple (should be able to enable/disable when needeed)

## Don't need to implement these
- No login/register page
- No external API calls, not for logs or anything


## Hook used in Claude Code
This is the hook used in claude code to call our app 
```sh
#!/bin/bash

# Hook script that transforms Claude Code events and sends them to the Electron app server
# Receives hook data via stdin, normalizes event types, and POSTs to the app's hook endpoint

HOOK_DATA=$(cat)

PAYLOAD=$(node -e "
  const hookData = $HOOK_DATA;
  const hookEvent = hookData.hook_event_name || 'unknown';
  const sessionId = hookData.session_id || 'unknown';
  const toolName = hookData.tool_name || 'unknown';

  // Map Claude Code hook event names to app-specific event types
  let eventType = 'message';
  switch (hookEvent) {
    case 'PreToolUse':
      eventType = 'tool_use';
      break;
    case 'PostToolUse':
      eventType = 'tool_result';
      break;
    case 'PostToolUseFailure':
      eventType = 'tool_failure';
      break;
    case 'UserPromptSubmit':
      eventType = 'thinking_start';
      break;
    case 'Stop':
      eventType = 'thinking_end';
      break;
    case 'PermissionRequest':
      eventType = 'permission_request';
      break;
    case 'Notification':
      eventType = 'notification';
      break;
    case 'SessionStart':
      eventType = 'session_start';
      break;
    case 'SessionEnd':
      eventType = 'session_end';
      break;
    case 'SubagentStop':
      eventType = 'subagent_complete';
      break;
    case 'PreCompact':
      eventType = 'compact_start';
      break;
  }

  // Build normalized payload with metadata for the app
  const payload = {
    agentId: sessionId,
    eventType: eventType,
    data: hookData
  };

  console.log(JSON.stringify(payload));
")

# POST the payload to the Electron app's hook server endpoint
curl -s -X POST "http://localhost:3067/hooks/agent-event" \
  -H "Content-Type: application/json" \
  -d "$PAYLOAD"

exit 0
```
